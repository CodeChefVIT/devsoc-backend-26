FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git build-base

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a static production binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/devsoc-api ./cmd/api

FROM alpine:3.18

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=builder /app/devsoc-api /app/devsoc-api

ENV ENV=production
EXPOSE 8080

USER app
ENTRYPOINT ["/app/devsoc-api"]
