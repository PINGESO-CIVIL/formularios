# División por integrante (Hito 2) y Plan de acción (Hito 3 — Integración)

> [!NOTE]
> Documento elaborado el **15 de diciembre de 2026** para el equipo de **`formularios` (PT4)** (**María**, **Diego** y **Francisca**), asignando responsabilidades según lo que cada integrante ya lideró en el repositorio, con fecha límite del **Hito 3: viernes 8 de enero de 2027**.

---

## Asignación de roles por integrante

| Integrante                           | Rol asignado                                        | Por qué le calza (trabajo previo en el repo)                                                                                   | Áreas principales                                                                                                           |
| ------------------------------------ | --------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------- |
| **María (`Maria_Fu_Co`)**            | **Backend, Contrato PT6 y Fallas entre Servicios**  | Lideró el esqueleto API, persistencia PostgreSQL/`sqlc`, JSON Schema 2020-12, saneamiento de errores 500 y los goldens E2E     | `apps/api/internal/service/`, `internal/api/`, `contracts/externos/`, `apps/api/e2e/integracion/`, `docs/modos-de-falla.md` |
| **Diego (`DiegoRaAr`)**              | **Entorno Integrado, CI/CD, Publicación y Calidad** | Lideró el pipeline Hito 2 (`#2`), autenticación JWKS (`#7`), contrato `usuarios-roles` y evidencia de SonarQube                | `.github/workflows/ci.yml`, `compose.integracion.yaml`, `docs/evidencia/`                                                   |
| **Francisca (`francisca-cavieres`)** | **Flujo de Negocio, Frontend Integrado y Demo**     | Lideró los 4 microcomponentes React (`#14`, `#15`), lógica de respuestas (`#11`), matriz `acceso_test.go`, `esquema_ui` y docs | `apps/web/`, `apps/api/e2e/`, `docs/demo-hito-3.md`, coordinación con grupos                                                |

---

## Parte 1 · Cierre y afinamiento de la checklist del Hito 2 (15 – 17 dic)

Objetivo: dejar el repositorio y las evidencias listos para el **100 % de la rúbrica (60/60)**.

### María — Backend y modos de falla pendientes

- [x] **Cerrar `MF-32` (validación cruzada `esquema_ui` ↔ `esquema`):** validar en `internal/service/esquema_ui.go` que todo campo nombrado en `orden`, `secciones[].campos`, `campos` y `visible_si.campo` exista en `esquema.properties`, devolviendo `422` por puntero `/esquema_ui/...` + tests unitarios/HTTP (PR #84, `974174e`).
- [x] **Cerrar `MF-06` (prueba dedicada de consultas lentas/timeout):** agregar prueba automatizada que simule consulta lenta y `/readyz` colgado verificando cancelación por deadline, pasando `MF-06` de `I` a `P` (PR #84, `974174e`).
- [x] **Endurecimiento y justificación (Criterio 3):** fijar `MaxBodyBytes` (256 KiB) explícito en los 3 endpoints de escritura de `respuestas.go` y agregar la nota en [`docs/modos-de-falla.md`](modos-de-falla.md) explicando por qué `Idempotency-Key` no aplica al servicio actual (sin mutaciones externas ni cupos/dinero) y cómo las mutaciones propias ya son seguras ante reintentos (PR #84, `974174e`).

### Diego — Evidencia SonarQube, Trivy, Gitleaks e higiene Git

- [x] **Actualizar evidencia de SonarQube al commit exacto presentado (`f22f267` y `main` `974174e` + `8ddd8ee`):** re-ejecutar `docker compose -f docker-compose.sonar.yaml run --build --rm analisis`, actualizar [`docs/evidencia/sonarqube-hito-2.md`](evidencia/sonarqube-hito-2.md), `sonarqube-hito-2.png` y [`docs/evidencia/cobertura-main.md`](evidencia/cobertura-main.md), y sincronizar ese enlace en la release `hito-2` y el issue `#31` (PR #86, `cb1ee37`, Criterio 5).
- [x] **Reunir evidencias de seguridad (Criterios 1 y 5, PR #86 [`docs/evidencia/seguridad-hito-2.md`](evidencia/seguridad-hito-2.md)):**
  - Capturas/enlaces del run en verde (`seguridad` e `imagen`) mostrando `trivy fs`, `trivy image api:ci`, `trivy image web:ci` (0 HIGH/CRITICAL con fix) y `gitleaks` (0 hallazgos).
  - Captura rápida de `lefthook` + `gitleaks` bloqueando un secreto falso en un commit local.
  - Confirmar protección de `main` en `PINGESO-CIVIL/formularios` y alinear remotos locales a `PINGESO-CIVIL/formularios.git`.

### Francisca — Evidencia E2E en rojo, demo real y narrativa

- [x] **Empaquetar evidencia del _run en rojo_ del E2E (Criterio 4):** captura del fallo en CI ([`e2e-rojo-ci-hito-2.png`](evidencia/e2e-rojo-ci-hito-2.png)) y diff contra `flujo_respuestas.golden.md` al quitar `WHERE estado = 'borrador'` (`200×10` y 12 registros de auditoría en vez de `200×1, 409×9` y 3 registros) en [`docs/evidencia/presentacion-hito-2.md`](evidencia/presentacion-hito-2.md) (PR #85).
- [x] **Preparar guion y evidencia de respaldo de funcionamiento real (Criterios 6, 7 y 8):**
  - Salidas reales verificables con **repositorio + commit**, `SELECT` real en PostgreSQL (`formularios`/`respuestas` + `auditoria` unidos por `request_id`), rechazo `403` (`MF-12`/`MF-14`), y error RFC 9457 (`422`/`409`) en [`docs/evidencia/presentacion-hito-2.md`](evidencia/presentacion-hito-2.md).
  - Lámina de estado transparente (integrado vs mock, bloqueo con PT6 por catálogo de permisos y plan concreto hacia el Hito 3) y guion cronometrado para **≤ 10 minutos**.

---

## Parte 2 · Plan de acción del Hito 3 por integrante (16 dic 2026 – 8 ene 2027)

Cada integrante lleva un **bloque completo de principio a fin**: lo implementa, lo prueba y deja su evidencia. Los bloques avanzan en paralelo y se juntan una sola vez, el **lunes 4 de enero**.

```mermaid
flowchart LR
  A["16-17 dic: acuerdos comunes"] --> D["Diego: entorno, CI y publicación"]
  A --> M["María: PT6 y fallas entre servicios"]
  A --> F["Francisca: flujo de negocio, web y demo"]
  D --> J["4 ene: juntar los tres bloques"]
  M --> J
  F --> J
  J --> E["6-8 ene: congelar, ensayar y entregar"]
```

> [!IMPORTANT]
> **Calendario:** no se planifica trabajo para el 24–25 dic ni el 31 dic–1 ene. Los bloques terminan el **miércoles 30 de diciembre**, se juntan el **lunes 4 de enero**, se congela `main` el **miércoles 6** y se entrega el **viernes 8**.

### Acuerdos que evitan esperas (los tres, 16 – 17 dic)

1. **Nadie espera `compose.integracion.yaml`.** Mientras no esté, cada uno levanta PT6 en su máquina desde el repo `usuarios-roles` y nuestro servicio con el `docker-compose.yaml` actual, que ya busca el JWKS en el puerto `5161`. Es solo para desarrollar: la entrega usa imágenes publicadas.
2. **Las pruebas reciben las direcciones por variables de entorno** (`INTEGRACION_API_URL`, `INTEGRACION_PT6_URL`), así que la misma prueba corre en el entorno local y en el integrado.
3. **Cada prueba crea sus propios datos por API:** pide su token a PT6 (`POST /api/dev/tokens`) y crea su formulario. Nadie depende de un seed ajeno.
4. **Archivos separados en `apps/api/e2e/integracion/`:** `flujo_test.go` (Francisca), `fallas_test.go` y `contrato_test.go` (María), con la etiqueta de compilación `integracion` y goldens separados en `apps/api/e2e/testdata/integracion/`.
5. **El job `integracion` ejecuta toda esa carpeta.** Diego lo deja funcionando con una prueba mínima, y las demás se suman sin volver a tocar el CI.

---

### Bloque de Diego · Entorno, CI y publicación

| Actividad concreta                                                                                                                                                             | Entregable verificable                                                 | Fecha tope |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------- | :--------: |
| Publicar `formularios-api`, `formularios-migrate` y `formularios-web` (esta con `VITE_MOCKS=false`) en `ghcr.io/pingeso-civil/*`, con tag y SHA, y dejar los paquetes públicos | `docker pull` sin iniciar sesión                                       |   18 dic   |
| Pedir a **PT6** por issue `integracion` que deje públicas sus imágenes y registre nuestros 3 permisos                                                                          | Issue abierto y enlazado en `docs/preguntas-abiertas.md`               |   16 dic   |
| Crear `compose.integracion.yaml` con nuestro servicio y PT6 desde imágenes publicadas, cada uno con su base y migraciones                                                      | `docker compose -f compose.integracion.yaml up -d` deja todo saludable |   23 dic   |
| Crear el job `integracion` con una prueba mínima: JWT real de PT6 con `401`, `403` y `200`/`201`, por `Bearer` y por cookie `sesion`                                           | Job en verde con la prueba mínima                                      |   29 dic   |
| Agregar `oasdiff` contra `hito-2` y la publicación del tag `hito-3`                                                                                                            | PR integrado con los 4 jobs en verde                                   |   30 dic   |

### Bloque de María · PT6 y fallas entre servicios

| Actividad concreta                                                                                                                              | Entregable verificable                 | Fecha tope |
| ----------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------- | :--------: |
| Escribir en `docs/modos-de-falla.md` las fallas entre servicios (`MF-50..`): PT6 caído, lento, que rechaza o responde fuera de contrato         | Modos de falla revisados por el equipo |   18 dic   |
| Actualizar `contracts/externos/usuarios-roles.yaml` desde la release `hito-2` de PT6, con la versión en el encabezado, y regenerar los clientes | `pnpm codegen` sin diferencias         |   18 dic   |
| Validar al arrancar las URLs de otros servicios que se usen y confirmar que no haya mocks fuera de las pruebas unitarias                        | Tests de configuración                 |   21 dic   |
| En la descarga del JWKS: reenviar `X-Request-Id` y registrar `servicio_destino`, `ruta`, `estado` y `duracion_ms`                               | PR con tests contra un servidor falso  |   23 dic   |
| Confirmar `503` con PT6 caído o con demora mayor a 5 s, y `/readyz` dependiente solo de nuestra base                                            | Tests contra un servidor falso         |   28 dic   |
| `contrato_test.go`: validar las respuestas reales de PT6 contra su contrato                                                                     | Prueba en verde contra PT6 real        |   29 dic   |
| `fallas_test.go`: detener PT6, comprobar el `503` y que no queden datos a medias. Guardar el run en rojo sin la protección                      | Golden de falla y evidencia en rojo    |   30 dic   |

> **Ojo con las llaves en memoria:** el JWKS se guarda 5 minutos. Si PT6 cae dentro de ese plazo, los tokens ya emitidos siguen funcionando. Para ver el `503`, la prueba debe partir con la API recién iniciada y PT6 detenido, usando un token emitido antes. Por lo mismo, el `X-Request-Id` solo llega a PT6 cuando se descargan las llaves.

### Bloque de Francisca · Flujo de negocio, web y demo

| Actividad concreta                                                                                                              | Entregable verificable                                   | Fecha tope |
| ------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- | :--------: |
| Elegir el **tercer servicio** (propuesta: TO; alternativa: PT1) y acordar por issue `integracion` qué operación nuestra usará   | Issue abierto y enlazado en `docs/preguntas-abiertas.md` |   18 dic   |
| Obtener la confirmación de ese grupo y la URL de su imagen. Si no responde, avisar al ayudante ese mismo día                    | Respuesta en el issue                                    |   23 dic   |
| Probar el frontend con `VITE_MOCKS=false` y sesión real de PT6, y corregir el parseo de punteros `/esquema/...` en `cliente.ts` | Flujo completo desde el navegador                        |   28 dic   |
| `flujo_test.go`: recorrido `PT6 → formularios → tercer servicio`. Guardar el run en rojo sin la protección que prueba           | Golden del flujo y evidencia en rojo                     |   30 dic   |
| Escribir `docs/demo-hito-3.md` (con script de datos por API) y actualizar el `README.md`                                        | Ambos documentos en revisión                             |   30 dic   |

> **Mientras el tercer grupo responde**, la prueba se desarrolla con un cliente temporal que hace sus mismas llamadas. Ese cliente **no cuenta como tercer servicio**: hay que reemplazarlo antes del 4 de enero.

---

### Juntar y entregar (4 – 8 ene)

| Actividad concreta                                                                                                                               |                  Responsable                  | Fecha tope |
| ------------------------------------------------------------------------------------------------------------------------------------------------ | :-------------------------------------------: | :--------: |
| Agregar el tercer servicio a `compose.integracion.yaml` y correr las pruebas de los tres bloques en el job `integracion`                         | **Diego**, con cada autor corrigiendo lo suyo |   4 ene    |
| Guardar los logs de una operación con el mismo `request_id` en los 3 servicios                                                                   |                 **Francisca**                 |   5 ene    |
| Integrar los últimos cambios, incluidos `README.md`, demo y modos de falla                                                                       |                 **Los tres**                  |   5 ene    |
| **Congelar `main`**: SonarQube, Trivy, Gitleaks y los 4 jobs en verde sobre ese commit. La evidencia va en la release, para no cambiar el commit |                   **Diego**                   |   6 ene    |
| Ensayar la demo desde cero, incluido PT6 caído                                                                                                   |                 **Los tres**                  |   7 ene    |
| Crear el tag y la release `hito-3` (`openapi.yaml`, SBOM, compose y versiones de proveedores) y abrir el issue "Entrega Hito 3"                  |                   **Diego**                   |   8 ene    |

Si el ensayo obliga a corregir código, se repiten SonarQube y el pipeline sobre el commit nuevo antes de crear el tag.

---

## Dependencias que quedan

| Quién espera          | A quién           | Qué                                             | Cómo se evita el bloqueo                                            |
| --------------------- | ----------------- | ----------------------------------------------- | ------------------------------------------------------------------- |
| **Los tres**          | Los tres          | Acuerdos comunes (17 dic)                       | Se cierran en una reunión corta                                     |
| **Diego**             | María y Francisca | Pruebas terminadas para el job final (4 ene)    | El job ya funciona antes con la prueba mínima                       |
| **María y Francisca** | Diego             | Entorno integrado para la corrida final (4 ene) | Hasta entonces usan PT6 en su máquina                               |
| **Diego**             | PT6               | Imágenes públicas y permisos registrados        | Desarrollo con PT6 local y `permisos_extra` en los tokens de prueba |
| **Francisca**         | Tercer grupo      | Confirmación e imagen publicada                 | Cliente temporal y aviso al ayudante el 23 dic                      |

---

## Balance de carga por integrante

| Integrante    | Foco Hito 2 (15–17 dic)                                                    | Foco Hito 3 (16 dic – 8 ene)                                                   |
| ------------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| **María**     | Cierre `MF-06`, `MF-32`, `MaxBodyBytes` y nota `Idempotency-Key`           | Contrato de PT6, logs salientes, resiliencia y pruebas de contrato y de fallas |
| **Diego**     | SonarQube sobre `f22f267`, Trivy/Gitleaks, hook secreto falso, higiene Git | Imágenes públicas, coordinación con PT6, entorno integrado, CI y entrega final |
| **Francisca** | Run en rojo E2E, capturas/guion de funcionamiento real y narrativa         | Tercer servicio, frontend real, prueba del flujo completo, README y demo       |
