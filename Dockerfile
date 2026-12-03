# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/kaiboard ./cmd/server

FROM alpine:3.21
ARG VERSION=dev
LABEL org.opencontainers.image.source="https://github.com/Azael-Tech-Training/kaiboard" \
      org.opencontainers.image.description="Kaiboard touch typing & article practice" \
      org.opencontainers.image.version="${VERSION}"
RUN apk add --no-cache ca-certificates su-exec wget \
    && addgroup -g 1000 kaiboard \
    && adduser -D -u 1000 -G kaiboard kaiboard \
    && mkdir -p /data
COPY --from=build /out/kaiboard /app/kaiboard
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
ENV PORT=8080 \
    KAIBOARD_DATA_DIR=/data
EXPOSE 8080
VOLUME ["/data"]
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${PORT}/health" >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/app/kaiboard"]
