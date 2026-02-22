# ── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Download dependencies first (cached layer)
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /app/bin/api ./cmd/api/

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM alpine:3.21

WORKDIR /app

# CA certs for TLS, tzdata for time zone support
RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /app/bin/api /app/api

# Viper requires the config file to exist (ReadInConfig).
# A blank file is enough — actual values come from env vars via AutomaticEnv().
RUN touch /app/app.env

EXPOSE 8080

ENTRYPOINT ["/app/api"]
