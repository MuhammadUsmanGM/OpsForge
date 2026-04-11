# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates git

# Copy go mod files first for better caching
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Build with version injection
ARG VERSION=dev
ARG BUILD_TIME=unknown
ARG CGO_ENABLED=0

RUN CGO_ENABLED=${CGO_ENABLED} GOOS=linux go build \
    -ldflags "-s -w -X devtool/internal/commands.Version=${VERSION} -X devtool/internal/commands.BuildTime=${BUILD_TIME}" \
    -o /devtool .

# Final stage - minimal image
FROM scratch

# Copy ca-certificates for HTTPS
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder /devtool /devtool

# Set entrypoint
ENTRYPOINT ["/devtool"]

# Default command
CMD ["--help"]
