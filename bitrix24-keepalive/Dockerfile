FROM blackdark93/dockerfiles-cron-s6:main@sha256:9c713754dbc64eef3f0a7da358d801087d40882fefc5bd15ab6751166392a7ee

LABEL MAINTAINER="blackdark93"

COPY bitrix24.sh .
RUN chmod +x bitrix24.sh

ENV DOCKER_USER=
ENV DOCKER_PASS=
ENV DOCKER_ACCOUNT=
