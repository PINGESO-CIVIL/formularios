#!/bin/sh
# Corre dentro del servicio "analisis" de docker-compose.sonar.yaml: crea el proyecto y un
# token temporal en el SonarQube local, analiza el repo (con las coberturas que generó la
# imagen) e imprime el Quality Gate y las métricas. El token se revoca al terminar.
set -eu

url="${SONAR_HOST_URL:-http://sonarqube:9000}"
clave=$(sed -n 's/^sonar.projectKey=//p' sonar-project.properties | tr -d '\r')
nombre_token="analisis-$(date +%s)"
# Credenciales del SonarQube local (solo escucha en 127.0.0.1). Se arman en tiempo de
# ejecución desde las variables del compose.
cabecera_admin="Authorization: Basic $(printf '%s:%s' "$SONAR_ADMIN_USER" "$SONAR_ADMIN_PASSWORD" | base64 | tr -d '\n')"

api() { curl -fsS -H "$cabecera_admin" "$@"; }

if ! api "$url/api/authentication/validate" | grep -q '"valid":true'; then
  echo "No se pudo entrar a SonarQube como $SONAR_ADMIN_USER."
  echo "Si cambió la clave de admin en la web, corra con SONAR_ADMIN_PASSWORD=<clave>."
  exit 1
fi

# Crear el proyecto la primera vez; si ya existe, SonarQube responde 400 y se sigue.
api -X POST "$url/api/projects/create" -d "project=$clave" -d "name=$clave" >/dev/null 2>&1 || true

token=$(api -X POST "$url/api/user_tokens/generate" -d "name=$nombre_token" \
  -d type=PROJECT_ANALYSIS_TOKEN -d "projectKey=$clave" |
  sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
trap 'api -X POST "$url/api/user_tokens/revoke" -d "name=$nombre_token" >/dev/null 2>&1 || true' EXIT

SONAR_TOKEN="$token" sonar-scanner \
  -Dsonar.host.url="$url" \
  -Dsonar.scm.disabled=true \
  -Dsonar.javascript.node.maxspace=1024 \
  -Dsonar.qualitygate.wait=true || true

echo
echo "================ Resultado de $clave ================"
api "$url/api/qualitygates/project_status?projectKey=$clave" |
  sed -n 's/.*"projectStatus":{"status":"\([A-Z_]*\)".*/Quality Gate: \1/p'
echo
api "$url/api/measures/component?component=$clave&metricKeys=bugs,vulnerabilities,security_hotspots,duplicated_lines_density,coverage" |
  tr '{' '\n' | sed -n 's/.*"metric":"\([a-z_]*\)","value":"\([^"]*\)".*/  \1: \2/p'
echo
echo "Detalle: http://127.0.0.1:9000/dashboard?id=$clave"
