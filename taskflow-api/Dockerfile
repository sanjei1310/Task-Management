FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/taskflow-api ./cmd/server

FROM alpine:3.21

RUN apk add --no-cache ca-certificates wget \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

WORKDIR /app
COPY --from=builder /out/taskflow-api /app/taskflow-api
RUN mkdir -p /app/data && chown -R appuser:appgroup /app

USER appuser

ENV PORT=8080
ENV DB_PATH=/app/data/taskflow.db
ENV GIN_MODE=release

EXPOSE 8080
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health || exit 1

ENTRYPOINT ["/app/taskflow-api"]
