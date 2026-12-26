FROM blackdark93/dockerfiles-cron-s6:main@sha256:593ba6b45b7c9aa8b09b3d9f7803c3467572e679390950b4f3eb2f6099ddf230

LABEL MAINTAINER="blackdark93"

COPY curler.sh .
RUN chmod +x curler.sh

ENV WEB1_MAIL=
ENV WEB1_PASS=
