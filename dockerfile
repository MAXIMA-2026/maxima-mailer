FROM golang:1.26.0-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /out/worker /usr/local/bin/worker
COPY --from=builder /src/internal/mailer/templates ./internal/mailer/templates
ENTRYPOINT ["/usr/local/bin/worker"]