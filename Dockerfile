FROM debian:stable-slim AS downloader
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && ver="$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n1)" \
    && curl -fsSL "https://go.dev/dl/${ver}.linux-$(dpkg --print-architecture).tar.gz" | tar -C /usr/local -xz

FROM debian:stable-slim
ENV PATH="/usr/local/go/bin:${PATH}" \
    HOME="/tmp"
RUN apt-get update \
    && apt-get install -y --no-install-recommends make \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --no-create-home --shell /usr/sbin/nologin mixamen
COPY --from=downloader /usr/local/go /usr/local/go
WORKDIR /app/test
USER mixamen
CMD ["make", "test"]