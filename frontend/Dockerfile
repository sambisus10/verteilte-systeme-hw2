# Frontend Dockerfile for Flutter web poker hand evaluator
# Expects pre-built Flutter web files in build/web/
# Build Flutter locally first: flutter build web --release
# Target: linux/amd64 for GKE nodes

FROM --platform=linux/amd64 nginx:1.25-alpine

# Remove default nginx config
RUN rm /etc/nginx/conf.d/default.conf

# Copy custom nginx config (includes API proxy to backend)
COPY nginx.conf /etc/nginx/conf.d/

# Copy pre-built Flutter web app
COPY build/web /usr/share/nginx/html

# Expose port
EXPOSE 80

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:80/ || exit 1

# Run nginx
CMD ["nginx", "-g", "daemon off;"]
