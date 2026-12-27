FROM golang:alpine

ENV HOME="/tmp"

RUN apk add --no-cache make \
    && adduser -D -H -S -s /sbin/nologin mixamen

WORKDIR /app/test
USER mixamen

CMD ["make", "test"]