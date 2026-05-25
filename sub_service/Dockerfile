# Build stage
FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o sub_service ./cmd/app

# Run stage
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/sub_service .
COPY migrations ./migrations
COPY .env .env

EXPOSE 8080

CMD ["./sub_service"]
