# syntax=docker/dockerfile:1
# Stage graph: base -> lockfile-resolve -> lockfile (export only)
#              base -> deps -> check (gate F1) | build -> runtime (gate F2, LAST stage = default target)

FROM node:24-alpine AS base
WORKDIR /app

# Lockfile bootstrap/refresh (run when package.json changes):
#   docker build --target lockfile --output type=local,dest=frontend ./frontend
FROM base AS lockfile-resolve
COPY package.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm install --package-lock-only --no-audit --no-fund

FROM scratch AS lockfile
COPY --from=lockfile-resolve /app/package-lock.json /

FROM base AS deps
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci --no-audit --no-fund

# Gate F1: three separate steps so the failing one is obvious.
FROM deps AS check
COPY . .
RUN npm run typecheck
RUN npm run lint
RUN npm run test:ci

# VITE_API_BASE_URL is baked into the bundle at build time (empty = same origin).
# Build and check are siblings: tsc/eslint/tests are F1's job, not this stage's.
FROM deps AS build
COPY . .
ARG VITE_API_BASE_URL=""
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL
RUN npm run build

# Gate F2 and default target: must stay the LAST stage. Compose healthcheck lives in compose.yaml.
# nginx-unprivileged listens on 8080 and runs as a non-root user.
FROM nginxinc/nginx-unprivileged:1.30-alpine AS runtime
COPY default.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
