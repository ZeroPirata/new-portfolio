FROM golang:1.26.2-alpine3.23 AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o app .

# ─── Runtime ─────────────────────────────────────────────────────────────────
FROM alpine:3.23

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -u 1001 appuser

WORKDIR /app

COPY --from=builder /app/app .
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/career.json .

RUN chown -R appuser:appuser /app
USER appuser

ARG PORT=8080
ENV PORT=${PORT}
EXPOSE ${PORT}

CMD ["./app"]
