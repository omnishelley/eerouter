# --- Frontend build ---
FROM node:20-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# --- Backend build ---
FROM golang:1.22-alpine AS backend-builder
ARG VERSION=dev
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# 将前端构建产物放到内嵌目录，编译时通过 -tags webdist 嵌入二进制。
COPY --from=web-builder /app/web/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=linux go build -tags webdist -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" -o /app/eerouter ./cmd/eerouter

# --- Runtime ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /app/eerouter /app/eerouter
# config.yaml is git-ignored (contains local credentials); ship the example as
# the base config. docker-compose overrides the connection settings with env vars.
COPY config.example.yaml /app/config.yaml
EXPOSE 8011
ENTRYPOINT ["/app/eerouter", "-config", "/app/config.yaml"]
