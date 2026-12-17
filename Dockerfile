FROM alpine:latest

ENV HOME="/tmp" \
    GOCACHE="/tmp/go-build" \
    GOPATH="/tmp/go" \
    GOMODCACHE="/tmp/go/pkg/mod"

RUN apk add --no-cache go make \
    && adduser -D -H -S -s /sbin/nologin mixamen \
    && mkdir -p /app/test

WORKDIR /app/test
USER mixamen

CMD ["make", "test"]