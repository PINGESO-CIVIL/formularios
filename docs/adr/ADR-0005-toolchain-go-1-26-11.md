# ADR-0005: Toolchain Go 1.26.11 en lugar de 1.26.5

- Estado: aceptado (aprobado por el jefe de proyecto el 2026-11-28, PR #42)
- Fecha: 2026-11-28
- Reemplazado por: [`ADR-0008`](ADR-0008-toolchain-go-1-26-12.md), cuando se apruebe
- Modifica: ADR-0004 (sección "Desviaciones registradas")

## Contexto

El DAS §3 fija `toolchain go1.26.5` y la imagen `golang:1.26.5-alpine3.23`. El mismo DAS
exige que el job `seguridad` pase govulncheck sin hallazgos.

Con `go1.26.5`, govulncheck v1.9.0 informa **12 vulnerabilidades de la biblioteca
estándar** alcanzables desde nuestro código (`net/http`, `crypto/tls`, `crypto/x509`,
`encoding/asn1`, `net/textproto`), entre ellas GO-2026-6859, GO-2026-6809 y GO-2026-6617.
La más reciente se corrige en `go1.26.11`. Con `1.26.5` el pipeline del DAS no puede
quedar en verde y el Hito 1 exige pipeline verde en `main`.

Versiones en los demás repos de `PINGESO-CIVIL` (rama `main`, 2026-11-28):

| Repo                                               | Toolchain   |
| -------------------------------------------------- | ----------- |
| usuarios-roles (plantilla de referencia, ADR-0004) | `go1.26.11` |
| gestor-de-info, gestor-documental                  | `go1.26.11` |
| Auditoria, notificaciones, PINGESO-extractor-ocr   | `go1.26.10` |

## Decisión

Usar `toolchain go1.26.11` y `golang:1.26.11-alpine3.23` fijada por digest
(`sha256:23f198931d4bd83b4f5a613bd75656257ae8bf832dcbc2db80e1050b5219ca2a`, el mismo de
`usuarios-roles`) en:

- `apps/api/go.mod` y `apps/web/servidor/go.mod` (`go 1.26.0` se mantiene);
- `apps/api/Dockerfile`, `apps/api/Dockerfile.migrate` y `apps/web/Dockerfile`;
- `go-version` de los jobs `calidad` y `seguridad` en `.github/workflows/ci.yml`.

Es un cambio de parche dentro de la misma versión menor: no cambia el lenguaje ni las
dependencias.

## Consecuencias

- govulncheck pasa sin hallazgos (verificado localmente con v1.9.0 en la API y en el
  spa-server) y el servicio queda alineado con la plantilla `usuarios-roles`.
- Quien desarrolle localmente necesita Go 1.26.11 (o `GOTOOLCHAIN=auto`, que lo descarga).
- Si aparecen nuevas vulnerabilidades en la biblioteca estándar, se sube el parche con
  otro ADR o actualizando este, siempre en un PR propio.
