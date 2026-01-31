FROM golang:1.25-alpine

RUN apk update && apk upgrade && \
    apk add --no-cache git

WORKDIR /app

RUN go install github.com/air-verse/air@latest
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

ENV PATH="/go/bin:${PATH}"

COPY go.mod go.sum ./

RUN go mod download

COPY . .

EXPOSE 8080

ENV ENV=production

CMD ["air", "-c", ".air.toml"]
