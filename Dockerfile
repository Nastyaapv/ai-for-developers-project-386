# syntax=docker/dockerfile:1

FROM node:24-alpine AS frontend-build
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend-build
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /app/web /app/data \
    && chown -R app:app /app
WORKDIR /app
COPY --from=backend-build --chown=app:app /out/server /app/server
COPY --from=frontend-build --chown=app:app /src/frontend/dist /app/web
ENV PORT=8080
ENV DATABASE_PATH=/app/data/calendar.db
ENV STATIC_DIR=/app/web
USER app
EXPOSE 8080
CMD ["/app/server"]
