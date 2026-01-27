FROM golang:1.25-alpine

RUN apk update && apk upgrade && \
    apk add --no-cache git

WORKDIR /app

RUN go install github.com/air-verse/air@latest

COPY go.mod go.sum ./

RUN go mod download

COPY . .

EXPOSE 8080

ENV ENV=production

CMD ["air", "-c", ".air.toml"]
