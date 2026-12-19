# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

FROM alpine@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
WORKDIR /app
ARG ZSTD_VERSION=1.5.6
RUN <<EOF
    apk add --repository=https://dl-cdn.alpinelinux.org/alpine/edge/community \
        "zstd~=${ZSTD_VERSION}"
EOF
