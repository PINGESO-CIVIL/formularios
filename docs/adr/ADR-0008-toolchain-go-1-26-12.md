# ADR-0008: Toolchain Go 1.26.12

- Estado: propuesto (pendiente de aprobación del jefe de proyecto)
- Fecha: 2026-12-15
- Reemplaza: ADR-0005

## Contexto

Con `go1.26.11`, el job `seguridad` falla: govulncheck v1.9.0 informa 5 vulnerabilidades de
la biblioteca estándar alcanzables desde nuestro código (entre ellas GO-2026-7051,
GO-2026-7049, GO-2026-7039 y GO-2026-7037). Las 5 se corrigen en `go1.26.12`.

El fallo no depende del cambio revisado, así que bloquea cualquier PR hacia `main`.
`usuarios-roles`, la plantilla de referencia, ya usa `go1.26.12`.

## Decisión

Usar `toolchain go1.26.12` y `golang:1.26.12-alpine3.24` fijada por digest
(`sha256:331a6c8bb44067c328e5bf9b1dece056b1583432ece8f14fd160166c12fc98ef`, el mismo de
`usuarios-roles`) en:

- `apps/api/go.mod` y `apps/web/servidor/go.mod` (`go 1.26.0` se mantiene);
- `apps/api/Dockerfile`, `apps/api/Dockerfile.migrate`, `apps/web/Dockerfile` y
  `sonar/Dockerfile`;
- `go-version` de los jobs `calidad` y `seguridad` en `.github/workflows/ci.yml`.

Se pasa de Alpine 3.23 a 3.24 porque no se publica `golang:1.26.12-alpine3.23`. Esa imagen
solo se usa para compilar: las imágenes finales mantienen su base.

## Consecuencias

- Quien desarrolle localmente necesita Go 1.26.12 (o `GOTOOLCHAIN=auto`, que lo descarga).
- Si aparecen nuevas vulnerabilidades en la biblioteca estándar, se sube el parche en un PR
  propio, con otro ADR o actualizando este.
