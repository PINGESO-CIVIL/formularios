# syntax=docker/dockerfile:1.7
# Imagen del análisis de SonarQube local (DAS §7). La usa docker-compose.sonar.yaml.
# Genera LCOV en el build y prepara las dependencias de Go para los E2E en ejecución.

FROM golang:1.26.11-alpine3.23@sha256:23f198931d4bd83b4f5a613bd75656257ae8bf832dcbc2db80e1050b5219ca2a AS go

FROM node:22.22.0-alpine3.23@sha256:e4bf2a82ad0a4037d28035ae71529873c069b13eb0455466ae0bc13363826e34 AS cobertura
COPY --from=go /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH \
    COREPACK_ENABLE_DOWNLOAD_PROMPT=0 \
    GOMODCACHE=/home/node/go/pkg/mod \
    GOTOOLCHAIN=local
RUN corepack enable && mkdir /src && chown node:node /src
USER node
WORKDIR /src
COPY --chown=node:node . .
RUN pnpm install --frozen-lockfile --ignore-scripts
RUN pnpm test:cobertura && go -C apps/api mod download

FROM sonarsource/sonar-scanner-cli:12.5.0.4351_8.5.0@sha256:8bb84373f00346f9a579adb7ccb2999f8cd050ab7167fa9ae08a16069de03c84
ENV PATH=/usr/local/go/bin:$PATH \
    CGO_ENABLED=0 \
    GOCACHE=/tmp/go-build \
    GOMODCACHE=/opt/go-modules \
    GOTOOLCHAIN=local
COPY --from=go /usr/local/go /usr/local/go
COPY --from=cobertura --chown=scanner-cli:scanner-cli /home/node/go/pkg/mod /opt/go-modules
COPY --from=cobertura --chown=scanner-cli:scanner-cli /src /usr/src
COPY --chown=scanner-cli:scanner-cli sonar/analizar.sh /opt/analizar.sh
USER scanner-cli
WORKDIR /usr/src
ENTRYPOINT ["sh", "/opt/analizar.sh"]
