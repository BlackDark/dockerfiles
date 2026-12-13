FROM blackdark93/dockerfiles-cron-s6:main@sha256:9c713754dbc64eef3f0a7da358d801087d40882fefc5bd15ab6751166392a7ee

LABEL MAINTAINER="blackdark93"

COPY curler.sh .
RUN chmod +x curler.sh

ENV WEB1_MAIL=
ENV WEB1_PASS=
