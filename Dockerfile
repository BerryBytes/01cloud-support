FROM golang:1.27.4-alpine AS base
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go mod tidy

FROM base AS lint
COPY --from=golangci/golangci-lint:v2.15.0-alpine /usr/bin/golangci-lint /usr/bin/golangci-lint
RUN golangci-lint run --timeout 10m0s ./pkg/... ./utils/... ./cmd/... ./client/... ./internal/...

FROM base AS test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM base AS builder
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/01cloud-support-http http/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/01cloud-support-grpc cmd/server/main.go


FROM alpine:latest
WORKDIR /app
