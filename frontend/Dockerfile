# Build stage
FROM node:22-alpine AS builder

WORKDIR /app

# if you located in China, you can use aliyun mirror to speed up
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# Install bash git dos2unix for TypeScript compiler
RUN apk add --no-cache bash git dos2unix

# if you located in China, you can use aliyun mirror to speed up
ARG NPM_REGISTRY=https://registry.npmmirror.com
ENV NPM_CONFIG_REGISTRY=${NPM_REGISTRY}
RUN npm config set registry ${NPM_REGISTRY}

# Install rush matching rush.json version
RUN npm install -g @microsoft/rush@5.147.1 || npm install -g @microsoft/rush@5.147.1 --registry=https://registry.npmjs.org

# Copy rush.json from root directory
COPY rush.json ./

# Copy the frontend source code (excluding node_modules and build artifacts)
COPY frontend/ ./frontend/

# Copy common directory for Rush
COPY common/ ./common/

# Convert line endings for shell scripts to Unix format
RUN find . -name "*.sh" -type f -exec dos2unix {} \;

# Install all dependencies
RUN rm -rf /app/common/temp && rush update --bypass-policy

# Use rush build to build @coze-studio/app and its workspace dependencies
RUN BUILD_BRANCH=opencoze-local rush build --to @coze-studio/app

# Production image stage
FROM nginx:1.25-alpine

ARG VERSION=1.0
LABEL org.opencontainers.image.title="mini-coze-studio-web" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.vendor="jim19770812" \
      org.opencontainers.image.source="https://github.com/jim19770812/mini-coze-studio"


# if you located in China, you can use aliyun mirror to speed up
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories
# Install necessary tools for SSL configuration
RUN apk add --no-cache bash

# Copy build artifacts to nginx static directory
COPY --from=builder /app/frontend/apps/coze-studio/dist /usr/share/nginx/html

EXPOSE 80

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
