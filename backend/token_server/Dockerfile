FROM golang:1.24-alpine AS builder

WORKDIR /build

# Copy go.mod and go.sum from the main backend
COPY backend/livekit/go.mod .
COPY backend/livekit/go.sum .

# Download dependencies
RUN go mod download

# Copy the token server source
COPY backend/token_server/main.go .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o token_server .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/token_server .

EXPOSE 8080

ENV PORT=8080

HEALTHCHECK --interval=10s --timeout=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

CMD ["./token_server"]
