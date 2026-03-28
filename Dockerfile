# Stage 1: Build frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build backend
FROM golang:1.23-alpine AS backend-builder
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN go build -o server ./cmd/server

# Stage 3: Production image
FROM alpine:3.20
WORKDIR /app
COPY --from=backend-builder /app/backend/server ./server
COPY --from=frontend-builder /app/backend/public ./public
COPY backend/config.json ./config.json

EXPOSE 3000
CMD ["./server", "-config", "config.json"]
