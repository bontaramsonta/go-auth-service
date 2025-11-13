# Build stage
FROM golang:1.25-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY  . .

# Run tests
RUN go test -v ./...

# Build the application
RUN go build -o main .

# Final stage
FROM alpine:latest

# Set working directory
WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Expose port 3000
EXPOSE 3000

# Run the application
CMD ["./main"]
