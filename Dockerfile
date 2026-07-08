FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .

RUN go mod tidy
RUN go build -o gateway-ppob-go-service ./cmd

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/gateway-ppob-go-service .

EXPOSE 8094

CMD ["./gateway-ppob-go-service"]
