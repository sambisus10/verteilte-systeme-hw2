#!/bin/bash
# HW2 Cleanup Script
# Deletes the hw2 namespace (removes all hw2 resources)
# Does NOT delete the cluster or registry (shared with other HWs)
# Usage: ./cleanup-hw2.sh

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

NAMESPACE="hw2"

echo -e "${YELLOW}Cleaning up HW2 resources...${NC}"
echo "This will delete namespace '$NAMESPACE' and all its resources."
echo ""

read -p "Are you sure? (y/N) " -n 1 -r
echo ""

if [[ $REPLY =~ ^[Yy]$ ]]; then
    kubectl delete namespace $NAMESPACE --ignore-not-found
    echo -e "${GREEN}HW2 cleanup complete.${NC}"
    echo "Note: Cluster and registry are kept for other homework assignments."
else
    echo "Cancelled."
fi
