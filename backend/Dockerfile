# Backend Dockerfile for Go REST poker hand evaluator
# Multi-stage build for smaller image size
# Target: linux/amd64 for GKE nodes

# Build stage
FROM --platform=linux/amd64 golang:1.22-alpine AS builder

WORKDIR /app

# Copy go mod file (no external dependencies, no go.sum needed)
COPY go.mod ./

# Copy source code
COPY *.go ./
COPY poker/ ./poker/
COPY api/ ./api/

# Build the binary with optimizations
# CGO_ENABLED=0 for static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /poker-server

# Runtime stage - using distroless for minimal attack surface
FROM --platform=linux/amd64 gcr.io/distroless/static-debian12:nonroot

WORKDIR /

# Copy the binary from builder
COPY --from=builder /poker-server /poker-server

# Expose HTTP port
EXPOSE 8080

# Run as non-root user
USER 65532:65532

# Run the binary
ENTRYPOINT ["/poker-server"]
