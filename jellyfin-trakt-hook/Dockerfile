# https://github.com/nodejs/docker-node/blob/main/docs/BestPractices.md
# TODO because multiarch build has problems with QEMU and Node we cannot use alpine here: https://github.com/nodejs/docker-node/issues/1798
FROM node:26.14.0-slim@sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389 AS base
WORKDIR /app

ENV PNPM_HOME="/opt/pnpm"
ENV COREPACK_HOME="/opt/corepack"
ENV PATH="$PNPM_HOME:$PATH"

RUN apt-get update && apt-get install -y \
    git \
    && rm -rf /var/lib/apt/lists/*

RUN npm install -g corepack

# Do it here to add the packageManager field to the package.json
RUN corepack enable \
    && corepack prepare pnpm@10 --activate \
    && corepack use pnpm@10

RUN pnpm config set store-dir ~/.pnpm-store

COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm,target=~/.pnpm-store pnpm install --frozen-lockfile

FROM base AS builder
COPY src src/
COPY esbuild.js ./

RUN pnpm run build

FROM base AS dev

ENV NODE_ENV=development
#ENV CLIENT_ID=
#ENV CLIENT_SECRET=
#ENV CONFIG_DIR=

# manually mount src etc

CMD [ "pnpm", "start" ]

# https://github.com/evanw/esbuild/issues/1921
FROM node:26.14.0-alpine@sha256:454d0b047f8c94058fee4e5c4c05c6ff84eb61989321c334cbb6f343f295a9eb AS prod
WORKDIR /app


RUN apk add --no-cache libstdc++ dumb-init

# TODO maybe in future. Results in breaking change
#USER node

COPY --from=builder /app/bundle.cjs /app/index.js

# ENV CLIENT_ID=
# ENV CLIENT_SECRET=
# ENV CONFIG_DIR=

EXPOSE 5000
USER 1000

# Run with dumb-init to not start node with PID=1, since Node.js was not designed to run as PID 1
CMD ["dumb-init", "node", "index.js"]
