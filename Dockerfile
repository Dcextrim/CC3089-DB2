FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o lab08 .

# ── runtime ──────────────────────────────────────────────────
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/lab08 .

CMD ["./lab08"]
