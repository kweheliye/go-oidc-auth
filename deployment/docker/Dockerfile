# ───────────────────────────────
# Stage 1 — Build the Go binary
# ───────────────────────────────
FROM golang:1.24-alpine AS builder

# Environment variables for static build
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

# Create app directory
WORKDIR /app

# Copy go.mod and go.sum first for dependency caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the code
COPY . .

# Build the binary
RUN go build -o main .

# ───────────────────────────────
# Stage 2 — Minimal runtime image
# ───────────────────────────────
FROM alpine:3.19

# Add certificates & timezone
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN adduser -D -g '' appuser

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Copy templates (if you use HTML templates)
COPY templates ./templates

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Run the binary
ENTRYPOINT ["./main"]
