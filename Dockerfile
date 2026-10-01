# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install dependencies first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /url-shortener ./cmd/server/main.go

# Final stage
FROM alpine:latest

WORKDIR /

# Copy binary from builder
COPY --from=builder /url-shortener /url-shortener

# Expose port
EXPOSE 8080

# Run the binary
CMD ["/url-shortener"]
