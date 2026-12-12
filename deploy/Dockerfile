# syntax=docker/dockerfile:1
# Build from the repo root: docker build -f deploy/Dockerfile .

# 1. Frontend
FROM node:24-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# 2. Go binary (the app auto-migrates on start, so there is no migrate step)
FROM golang:1.27-alpine AS build
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# 3. Runtime: no shell, no package manager, non-root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /app/server
COPY --from=web /src/frontend/dist /app/dist
USER nonroot:nonroot
ENV PORT=8080 STATIC_DIR=/app/dist
EXPOSE 8080
CMD ["/app/server"]
