FROM golang:1.26.2-alpine AS base

WORKDIR /workspace/backend

RUN apk add --no-cache ca-certificates git nodejs npm
RUN go install github.com/air-verse/air@v1.61.7
RUN go install -tags "postgres,mysql" github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.1

COPY backend/go.mod backend/go.sum ./
RUN go mod download

FROM base AS dev

WORKDIR /app

COPY backend/. ./

EXPOSE 8080

CMD ["/bin/sh", "-c", "migrate -path /app/migrations -database \"$DATABASE_URL\" up && air -c .air.toml"]

FROM base AS builder

COPY backend/. ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /tmp/server ./cmd/server
# Build entrypoint
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /tmp/entrypoint ./entrypoint.go
RUN chmod +x /tmp/server /tmp/entrypoint
WORKDIR /tmp
RUN mkdir docs
RUN WRITE_SPEC_ONLY=true ./server

FROM node:22-alpine AS frontend-builder

WORKDIR /workspace/frontend

COPY frontend/package.json frontend/package-lock.json* ./
RUN npm ci
COPY frontend/. ./
COPY --from=builder /tmp/docs/openapi.json ./
RUN HEY_API_INPUT=openapi.json npm run generate:client
RUN npm run build
# Ensure files are world-readable for arbitrary UIDs (OpenShift)
RUN chmod -R a+rX /workspace/frontend/dist

FROM alpine:3.18 AS prod

WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=builder /tmp/server /app/server
COPY --from=builder /tmp/entrypoint /app/entrypoint
COPY --from=frontend-builder /workspace/frontend/dist /static
COPY --from=base /go/bin/migrate /usr/local/bin/migrate
COPY --from=builder /workspace/backend/migrations /app/migrations
COPY --from=builder /workspace/backend/config /app/config

EXPOSE 8080

ENTRYPOINT ["/app/entrypoint"]
