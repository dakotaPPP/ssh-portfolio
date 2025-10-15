# Multi-stage build for SSH Portfolio
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install SSH client and terminal support with terminfo database
RUN apk --no-cache add openssh-client ncurses-terminfo

# Create app user
RUN adduser -D -s /bin/sh appuser

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/main .

# Copy data files
COPY --from=builder /app/data ./data

# Create directory for host keys (app will generate its own)
RUN mkdir -p /app && chown appuser:appuser /app

# Set terminal environment variables for proper TUI support
ENV TERM=xterm-256color
ENV COLORTERM=truecolor
ENV TERM_PROGRAM=ssh
ENV LANG=en_US.UTF-8
ENV FORCE_COLOR=1
ENV NO_COLOR=

# Switch to non-root user
USER appuser

# Expose SSH port
EXPOSE 2222

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD nc -z localhost 2222 || exit 1

# Run the application
CMD ["./main"]
