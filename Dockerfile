FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY . .
RUN go mod download

RUN go build -o bot ./cmd/bot

# Use a minimal image for running
FROM alpine:latest

WORKDIR /app

# Copy the built binary and .env file
COPY --from=builder /app/bot .
COPY .env .

# Run the bot
CMD ["./bot"]