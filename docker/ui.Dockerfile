FROM node:24-bookworm-slim

ARG PNPM_VERSION=12.30.1
ARG PLAYWRIGHT_VERSION=1.66.1

ENV DEBIAN_FRONTEND=noninteractive \
    HOME=/tmp \
    XDG_CACHE_HOME=/tmp/.cache \
    XDG_CONFIG_HOME=/tmp/.config \
    XDG_DATA_HOME=/tmp/.local/share \
    PNPM_HOME=/tmp/.pnpm \
    PNPM_STORE_DIR=/pnpm-store \
    PNPM_CONFIG_STORE_DIR=/pnpm-store \
    PLAYWRIGHT_BROWSERS_PATH=/ms-playwright

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        git \
    && rm -rf /var/lib/apt/lists/*

RUN npm install -g "pnpm@${PNPM_VERSION}" \
    && npm cache clean --force

RUN mkdir -p /ms-playwright /pnpm-store /workspace/ui \
    && npx --yes "playwright@${PLAYWRIGHT_VERSION}" install --with-deps chromium \
    && chmod -R a+rX /ms-playwright \
    && chmod 1777 /pnpm-store \
    && rm -rf /var/lib/apt/lists/* /root/.npm /tmp/*

WORKDIR /workspace/ui

EXPOSE 20001
