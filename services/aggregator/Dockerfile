FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod .
COPY . .

RUN go build -o aggregator ./cmd

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/aggregator .

EXPOSE 8080

CMD ["./aggregator"]