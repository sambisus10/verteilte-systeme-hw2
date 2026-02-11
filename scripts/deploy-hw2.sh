#!/bin/bash
# HW2 Deployment Script for Texas Hold'em Poker Hand Evaluator (REST)
# Usage: ./deploy-hw2.sh <project-id> [zone]

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Get the absolute path to the project root
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Configuration
PROJECT_ID=${1:-}
ZONE=${2:-us-central1-a}
CLUSTER_NAME="temperature-converter"
NAMESPACE="hw2"
REPO_NAME="docker-repo"

if [ -z "$PROJECT_ID" ]; then
    echo -e "${RED}Error: PROJECT_ID is required${NC}"
    echo "Usage: $0 <project-id> [zone]"
    exit 1
fi

echo -e "${GREEN}=== HW2: Texas Hold'em Poker Hand Evaluator (REST) Deployment ===${NC}"
echo "Project: $PROJECT_ID"
echo "Zone: $ZONE"
echo "Namespace: $NAMESPACE"
echo "Project Root: $PROJECT_ROOT"
echo ""

# Step 1: Configure gcloud
echo -e "${YELLOW}Step 1: Configuring gcloud...${NC}"
gcloud config set project $PROJECT_ID
gcloud config set compute/zone $ZONE

# Step 2: Enable APIs
echo -e "${YELLOW}Step 2: Enabling required APIs...${NC}"
gcloud services enable container.googleapis.com
gcloud services enable artifactregistry.googleapis.com

# Step 3: Create Artifact Registry (if not exists)
echo -e "${YELLOW}Step 3: Creating Artifact Registry...${NC}"
if gcloud artifacts repositories describe $REPO_NAME --location=us-central1 &>/dev/null; then
    echo "Repository $REPO_NAME already exists"
else
    gcloud artifacts repositories create $REPO_NAME \
        --repository-format=docker \
        --location=us-central1 \
        --description="Docker repository for homework assignments"
fi

# Step 4: Create cluster (if not exists) - reuse from HW1
echo -e "${YELLOW}Step 4: Creating GKE cluster...${NC}"
if gcloud container clusters describe $CLUSTER_NAME --zone $ZONE &>/dev/null; then
    echo "Cluster $CLUSTER_NAME already exists"
else
    gcloud container clusters create $CLUSTER_NAME \
        --zone $ZONE \
        --num-nodes 3 \
        --enable-autoscaling \
        --min-nodes 1 \
        --max-nodes 10 \
        --machine-type e2-medium \
        --enable-autorepair \
        --enable-autoupgrade
fi

# Get credentials
gcloud container clusters get-credentials $CLUSTER_NAME --zone $ZONE

# Step 5: Create namespace
echo -e "${YELLOW}Step 5: Creating namespace $NAMESPACE...${NC}"
kubectl create namespace $NAMESPACE --dry-run=client -o yaml | kubectl apply -f -

# Step 6: Configure Docker
echo -e "${YELLOW}Step 6: Configuring Docker for Artifact Registry...${NC}"
gcloud auth configure-docker us-central1-docker.pkg.dev --quiet

# Step 7: Build and push backend
echo -e "${YELLOW}Step 7: Building and pushing backend...${NC}"
cd "$PROJECT_ROOT/backend"
docker buildx build --platform linux/amd64 \
    -t us-central1-docker.pkg.dev/$PROJECT_ID/$REPO_NAME/backend-hw2:latest \
    --push .

# Step 8: Deploy backend
echo -e "${YELLOW}Step 8: Deploying backend to Kubernetes...${NC}"
cd "$PROJECT_ROOT/k8s"

cat namespace.yaml | kubectl apply -f -
cat backend-deployment.yaml | sed "s/PROJECT_ID/$PROJECT_ID/g" | kubectl apply -f -
kubectl apply -f backend-service.yaml
kubectl apply -f backend-hpa.yaml

# Wait for backend to be ready
echo -e "${YELLOW}Waiting for backend pods to be ready...${NC}"
kubectl rollout status deployment/backend -n $NAMESPACE --timeout=120s

# Step 9: Build and push frontend
echo -e "${YELLOW}Step 9: Building and pushing frontend...${NC}"
cd "$PROJECT_ROOT/frontend"
source ~/.zprofile 2>/dev/null || true
flutter pub get
# No BACKEND_URL needed - nginx proxies /api/* to backend-service
flutter build web --release
docker buildx build --platform linux/amd64 \
    -t us-central1-docker.pkg.dev/$PROJECT_ID/$REPO_NAME/frontend-hw2:latest \
    --push .

# Step 10: Deploy frontend
echo -e "${YELLOW}Step 10: Deploying frontend to Kubernetes...${NC}"
cd "$PROJECT_ROOT/k8s"
cat frontend-deployment.yaml | sed "s/PROJECT_ID/$PROJECT_ID/g" | kubectl apply -f -
kubectl apply -f frontend-service.yaml

# Wait for frontend external IP
echo -e "${YELLOW}Waiting for frontend external IP...${NC}"
FRONTEND_IP=""
while [ -z "$FRONTEND_IP" ]; do
    FRONTEND_IP=$(kubectl get svc frontend-service -n $NAMESPACE -o jsonpath='{.status.loadBalancer.ingress[0].ip}' 2>/dev/null || true)
    if [ -z "$FRONTEND_IP" ]; then
        echo "Waiting for external IP..."
        sleep 10
    fi
done
echo -e "${GREEN}Frontend External IP: $FRONTEND_IP${NC}"

# Summary
echo ""
echo -e "${GREEN}=== HW2 Deployment Complete ===${NC}"
echo ""
echo "Namespace: $NAMESPACE"
echo ""
echo "Frontend URL: http://$FRONTEND_IP"
echo "  (API is proxied through frontend nginx at /api/*)"
echo ""
echo "View pods:"
echo "  kubectl get pods -n $NAMESPACE"
echo ""
echo "View HPA:"
echo "  kubectl get hpa -n $NAMESPACE"
echo ""
echo "Test API directly (port-forward):"
echo "  kubectl port-forward svc/backend-service 8080:8080 -n $NAMESPACE"
echo "  curl -X POST http://localhost:8080/api/evaluate -H 'Content-Type: application/json' -d '{\"holeCards\":[\"HA\",\"SA\"],\"communityCards\":[\"DK\",\"SK\",\"HK\",\"C2\",\"D3\"]}'"
