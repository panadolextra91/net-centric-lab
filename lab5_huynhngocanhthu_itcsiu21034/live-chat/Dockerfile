# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the server binary (CGO_ENABLED=0 for a scratch-compatible binary)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o live-chat .

# Runtime stage — minimal image
FROM alpine:3.19

# Install ca-certificates for HTTPS, then clean up
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy static files and binary from builder
COPY --from=builder /app/live-chat .
COPY static/ ./static/

# Expose the WebSocket/HTTP port
EXPOSE 8080

# Run the server
CMD ["./live-chat"]
