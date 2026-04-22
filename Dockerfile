FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/build/server ./cmd/api/

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/build/server ./server
COPY --from=builder /app/migrations ./migrations
EXPOSE 8084
CMD ["./server"]
