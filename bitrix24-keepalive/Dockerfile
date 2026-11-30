FROM blackdark93/dockerfiles-cron-s6:main@sha256:57b4980808d2a96bdd26e6a0ad1a3348e8f40134916da6246b64f6dbb9a48ff1

LABEL MAINTAINER="blackdark93"

COPY bitrix24.sh .
RUN chmod +x bitrix24.sh

ENV DOCKER_USER=
ENV DOCKER_PASS=
ENV DOCKER_ACCOUNT=
