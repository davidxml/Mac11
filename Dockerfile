# Stage 1: Build static Go binary
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Cache Go module downloads separately from application source changes
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE
RUN test -n "$SERVICE" || (echo "ERROR: SERVICE build-arg is required (core-service or notification-service)" && exit 1)

# Build a statically linked, symbol-stripped Linux binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o /app/bin/service \
    ./cmd/${SERVICE}

# Stage 2: Minimal, hardened runtime image
FROM alpine:3.21

# ca-certificates: required for TLS connections to MongoDB Atlas and Gmail SMTP
# tzdata: ensures accurate time.Location / UTC scheduling for subscription renewals
RUN apk --no-cache add ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/bin/service /app/service
RUN chown appuser:appgroup /app/service

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/service"]