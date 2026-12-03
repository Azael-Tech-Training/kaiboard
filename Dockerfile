# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/kaiboard ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget \
    && addgroup -g 1000 kaiboard \
    && adduser -D -u 1000 -G kaiboard kaiboard \
    && mkdir -p /data \
    && chown kaiboard:kaiboard /data
WORKDIR /app
COPY --from=build /out/kaiboard /app/kaiboard
COPY web ./web
USER kaiboard
EXPOSE 8080
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/app/kaiboard", "-port", "8080", "-dir", "/data"]
