
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY min_servers ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/min_server .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/min_server .

EXPOSE 5215 5316 5417

CMD ["./min_server"]
