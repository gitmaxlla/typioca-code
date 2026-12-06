# syntax=docker/dockerfile:1.7

FROM golang:1.22-alpine AS build
WORKDIR /app

COPY src/go.mod src/go.sum ./src/
RUN --mount=type=cache,target=/go/pkg/mod \
    cd src && go mod download

COPY src/ ./src/
COPY scripts/ ./scripts/

# Vendoring keeps the test image independent of the module cache, which is not
# copied into the image when BuildKit cache mounts are used.
ARG VERSION=docker
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd src && go mod vendor && \
    CGO_ENABLED=0 go build -trimpath -tags netgo \
      -ldflags "-s -w -X 'github.com/bloznelis/typioca/cmd.Version=${VERSION}'" \
      -o /app/typioca .

RUN chmod +x ./scripts/test

FROM build AS test
CMD ["./scripts/test"]

FROM alpine:3.20 AS runtime
RUN apk add --no-cache ca-certificates && \
    adduser -D -u 10001 typioca && \
    mkdir -p /data/cache /data/config && \
    chown -R typioca:typioca /data

COPY --from=build /app/typioca /usr/local/bin/typioca

ENV HOME=/data \
    XDG_CACHE_HOME=/data/cache \
    XDG_CONFIG_HOME=/data/config

USER typioca
EXPOSE 2229
VOLUME ["/data"]

ENTRYPOINT ["typioca"]
CMD ["serve", "--bind", "0.0.0.0", "--port", "2229", "--key", "/data/hostkey"]
