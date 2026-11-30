#!/bin/sh
set -eu

: "${TEST_DATABASE_URL:?Configura TEST_DATABASE_URL con la base PostgreSQL de pruebas}"
case "$(go env GOOS)" in
  windows)
    printf '%s\n' 'Ejecuta la cobertura Go en Linux, macOS o WSL para cerrar la API con SIGTERM.' >&2
    exit 1
    ;;
esac

cd "$(dirname "$0")/../apps/api"
temporal=$(mktemp -d)
trap 'rm -rf -- "$temporal"' EXIT
rm -f coverage.out
mkdir "$temporal/datos"
go build -cover -covermode=atomic -o "$temporal/api" ./cmd/api
API_E2E_BINARIO="$temporal/api" GOCOVERDIR="$temporal/datos" go test -count=1 -v ./e2e/...
go tool covdata textfmt -i "$temporal/datos" -o "$temporal/coverage.out"
if ! awk 'NR > 1 && $NF > 0 { ejecutado = 1 } END { exit !ejecutado }' "$temporal/coverage.out"; then
  printf '%s\n' 'La API no produjo cobertura con líneas ejecutadas.' >&2
  exit 1
fi
resumen=$(go tool cover -func="$temporal/coverage.out")
mv "$temporal/coverage.out" coverage.out
printf '%s\n' "$resumen" | tail -n 1
