# ADR-0007: react-router 8.5.1 en lugar de 8.3.0

- Estado: aceptado
- Fecha: 2026-12-01

## Contexto

El DAS §3 fija `react-router` **8.3.0** en el catalog de `pnpm-workspace.yaml`. El
mismo DAS exige que el job `seguridad` pase Trivy con 0 hallazgos HIGH o CRITICAL que
tengan corrección disponible.

El 2026-12-01 Trivy v0.76.1 empezó a informar dos vulnerabilidades HIGH en 8.3.0, ambas
corregidas en 8.5.1:

| CVE             | Severidad | Descripción                                       | Corregida en  |
| --------------- | --------- | ------------------------------------------------- | ------------- |
| CVE-2026-139995 | HIGH      | Denegación de servicio sin autenticación          | 7.18.5, 8.5.1 |
| CVE-2026-139996 | HIGH      | Prototype pollution en el `turbo-stream` incluido | 7.18.5, 8.5.1 |

La versión no cambió en el repositorio: se publicaron los CVE. Por eso el job
`seguridad` falla en todos los PRs y en `main` hasta subir la versión. `.trivyignore.yaml`
no corresponde: el DAS lo reserva para hallazgos sin corrección.

## Decisión

Subir `react-router` a **8.5.1** en el catalog, la primera versión que corrige ambos CVE,
en un PR propio como pide el DAS §3.

- Es un cambio menor dentro de la versión 8. `apps/web/src` hoy no importa
  `react-router`, así que no cambia el comportamiento de la app.
- Agrega una sola dependencia transitiva: `@remix-run/route-pattern` 0.22.1, de React
  Router.
- Con 8.5.1, Trivy v0.76.1 informa 0 HIGH/CRITICAL en `pnpm-lock.yaml`, `apps/api/go.mod` y
  `apps/web/servidor/go.mod`.

## Consecuencias

- Las versiones del repo se desvían de la tabla del DAS §3 en este paquete, igual que el
  toolchain de Go (`ADR-0005`). Requiere el visto bueno del jefe de proyecto.
- Cuando el DAS actualice su tabla a una versión 8.5.x o posterior, este ADR queda
  reemplazado.
