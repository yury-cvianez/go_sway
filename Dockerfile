
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY min_servers ./min_servers
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./min_servers

FROM alpine:latest as appserver
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 5215 5316 5417
CMD ["./server"]

FROM golang:1.26-alpine AS builder2
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY src ./src
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/proxyserver ./src

FROM alpine:latest as appproxy
WORKDIR /app
COPY --from=builder2 /app/proxyserver .
EXPOSE 3000
CMD ["./proxyserver"]
