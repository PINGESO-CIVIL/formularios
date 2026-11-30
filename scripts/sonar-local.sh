#!/bin/sh
# Análisis de SonarQube en local (DAS §7), con sonar-project.properties. Linux + Docker.
#
# 1. Levanta SonarQube Community en http://127.0.0.1:9000 (solo en esta máquina).
# 2. Genera la cobertura: go test de la API (apps/api/coverage.out) y Vitest del front
#    (apps/web/coverage/lcov.info).
# 3. Corre el escáner y muestra el Quality Gate y las métricas principales.
#
# Primera vez: corra el script para levantar SonarQube, abra http://127.0.0.1:9000, entre
# como admin/admin, cambie la clave, cree el proyecto con la clave de sonar.projectKey y
# genere un token de análisis. Luego, cada vez:
#
#   SONAR_TOKEN=<token> sh scripts/sonar-local.sh
#
# El token va en una variable de entorno, nunca en un archivo del repo. Docker necesita
# unos 3 GB de memoria y 6 GB de disco libres.
set -eu

SONAR_HOST_URL="${SONAR_HOST_URL:-http://127.0.0.1:9000}"
IMAGEN_SONARQUBE="sonarqube:26.11.0.134175-community@sha256:7b2296713a92b8ea0dd7a083a25faadc59376c9a1e6daf2744a89711c54ea1ba"
IMAGEN_ESCANER="sonarsource/sonar-scanner-cli:12.5.0.4351_8.5.0@sha256:8bb84373f00346f9a579adb7ccb2999f8cd050ab7167fa9ae08a16069de03c84"

raiz=$(cd "$(dirname "$0")/.." && pwd)
cd "$raiz"
clave=$(sed -n 's/^sonar.projectKey=//p' sonar-project.properties | tr -d '\r')

if ! docker ps --format '{{.Names}}' | grep -qx sonarqube-local; then
  # Memoria acotada: con los valores por defecto el servidor y el analizador de
  # TypeScript no caben juntos en ~3 GB y el contenedor muere por OOM.
  docker start sonarqube-local >/dev/null 2>&1 ||
    docker run -d --name sonarqube-local -p 127.0.0.1:9000:9000 \
      -e SONAR_WEB_JAVAOPTS="-Xmx384m" -e SONAR_CE_JAVAOPTS="-Xmx512m" \
      -e SONAR_SEARCH_JAVAOPTS="-Xms384m -Xmx384m" "$IMAGEN_SONARQUBE" >/dev/null
fi
echo "Esperando a SonarQube en $SONAR_HOST_URL ..."
until curl -fs "$SONAR_HOST_URL/api/system/status" | grep -q '"status":"UP"'; do sleep 3; done

: "${SONAR_TOKEN:?SonarQube está arriba: cree el token en $SONAR_HOST_URL y defina SONAR_TOKEN}"

echo "Generando cobertura..."
pnpm test:api:cobertura
pnpm test:cobertura

echo "Analizando..."
docker run --rm --network host -u "$(id -u):$(id -g)" \
  -e SONAR_HOST_URL="$SONAR_HOST_URL" -e SONAR_TOKEN="$SONAR_TOKEN" \
  -v "$raiz:/usr/src" "$IMAGEN_ESCANER" \
  -Dsonar.javascript.node.maxspace=1024 -Dsonar.qualitygate.wait=true || true

echo
curl -fs -H "Authorization: Bearer $SONAR_TOKEN" "$SONAR_HOST_URL/api/qualitygates/project_status?projectKey=$clave"
echo
curl -fs -H "Authorization: Bearer $SONAR_TOKEN" "$SONAR_HOST_URL/api/measures/component?component=$clave&metricKeys=bugs,vulnerabilities,security_hotspots,coverage,duplicated_lines_density"
echo
echo "Detalle: $SONAR_HOST_URL/dashboard?id=$clave"
