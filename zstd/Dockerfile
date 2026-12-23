# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

WORKDIR /app
# renovate: datasource=github-releases packageName=facebook/zstd
ARG ZSTD_VERSION=1.6.0
RUN <<EOF
    apk add --no-cache --repository=https://dl-cdn.alpinelinux.org/alpine/edge/main \
        "zstd~=${ZSTD_VERSION}"
EOF
