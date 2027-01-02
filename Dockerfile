FROM golang:1.26-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GO111MODULE=on

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && go build -trimpath -ldflags="-s -w" -o /out/cron ./cmd/cron

FROM alpine:3.23

RUN apk add --no-cache ca-certificates tzdata wget \
 && adduser -D -H -u 1000 app

WORKDIR /app

COPY --from=builder /out/server /out/cron /app/
COPY configs /app/configs
COPY migrations /app/migrations
COPY openapidocs /app/openapidocs
COPY manage/dist /app/manage/dist

RUN mkdir -p /app/logs && chown -R app:app /app

USER app

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8080/health >/dev/null || exit 1

ENTRYPOINT ["/app/server", "-config", "/app/configs/config.prod.yaml"]
