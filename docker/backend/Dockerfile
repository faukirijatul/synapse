# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install build dependecies (only needed at build time)
RUN app add --no-cache git ca-certificates

# Copy dependecy files first (laverage Docker cache)
COPY go.mod go.sum ./

# Download dependencies (only if go.sum changed)
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/

# Run satge (production)
FROM alpine:3.21

# Create non-root user (security best practice)
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server .

# Set ownership to non-root user
RUN chown -R appuser:appgruop /app

# Switch to non-root user
USER appuser

# Export port
EXPOSE 8080

# Healt check
HEALTHCHECK --interval=30s --timeout=30s --start-period=5s --retries=3 \
    CMD ["wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/healt"] || exit 1

# Entry point
CMD ["./server"]