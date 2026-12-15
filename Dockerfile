
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY min_servers ./min_servers

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./min_servers

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 5215 5316 5417

CMD ["./server"]
