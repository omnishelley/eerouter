# --- Frontend build ---
FROM node:20-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# --- Backend build ---
FROM golang:1.22-alpine AS backend-builder
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/eerouter ./cmd/eerouter

# --- Runtime ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /app/eerouter /app/eerouter
COPY --from=web-builder /app/web/dist /app/web/dist
# config.yaml is git-ignored (contains local credentials); ship the example as
# the base config. docker-compose overrides the connection settings with env vars.
COPY config.example.yaml /app/config.yaml
EXPOSE 8011
ENTRYPOINT ["/app/eerouter", "-config", "/app/config.yaml"]
