FROM golangci/golangci-lint:v1.31.0-alpine AS base
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go mod tidy

FROM base as lint
RUN golangci-lint run --timeout 10m0s ./pkg/... ./utils/... ./cmd/... ./client/... ./internal/...

FROM base as test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM base as builder
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/01cloud-support-http http/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/01cloud-support-grpc cmd/server/main.go


FROM alpine:latest
WORKDIR /app
