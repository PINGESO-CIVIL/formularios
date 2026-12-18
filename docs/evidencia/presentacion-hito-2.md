# Evidencia y guion de presentación — Hito 2 (`formularios` / PT4)

Paquete de respaldo y guion cronometrado para la defensa del **Hito 2** del servicio
**`formularios` (PT4)**, cubriendo los criterios **4, 6, 7 y 8** de la rúbrica según
la asignación del equipo en [`docs/plan-roles-hito-2-y-hito-3.md`](../plan-roles-hito-2-y-hito-3.md).

## Identificación verificable

| Dato                       | Valor                                                                                                                                                                             |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Repositorio                | [`PINGESO-CIVIL/formularios`](https://github.com/PINGESO-CIVIL/formularios)                                                                                                       |
| Tag de entrega Hito 2      | [`hito-2`](https://github.com/PINGESO-CIVIL/formularios/releases/tag/hito-2) (`f22f267`)                                                                                          |
| Punta de `main` verificada | [`cb1ee37`](https://github.com/PINGESO-CIVIL/formularios/commit/cb1ee37) (incluye PR #83 Go `1.26.12`, PR #84 cierre backend `974174e`, PR #85 y PR #86 evidencia final + 80,6 %) |
| Evidencias complementarias | [`sonarqube-hito-2.md`](sonarqube-hito-2.md) (`f22f267`) · [`cobertura-main.md`](cobertura-main.md) (`974174e` + `8ddd8ee`) · [`seguridad-hito-2.md`](seguridad-hito-2.md)        |
| Motor de base de datos     | `postgres:17.11@sha256:ff87138949ad9a46f32ff23bd6852b52ce024a13dffe9b4087be98292cdd3b4f`                                                                                          |
| Migraciones aplicadas      | `00001_esquema_inicial.sql` y `00002_codigo_y_respuesta_unica.sql` (`goose v3.24.1`)                                                                                              |
| Fecha de captura y cierre  | 16–17 de diciembre de 2026                                                                                                                                                        |

> [!NOTE]
> La ejecución en vivo de la sección 2 se capturó el 16 de diciembre sobre `119d0b7`; el PR #84 (`974174e`) añadió sobre esa misma base el plazo de 5 s (`MF-06`), la validación cruzada de `esquema_ui` al publicar (`MF-32`) y `MaxBodyBytes` de 256 KiB en respuestas sin alterar el contrato ni los flujos demostrados.

---

## 1. Evidencia del _run en rojo_ del E2E (Criterio 4)

El DAS §9 exige comprobar que la prueba E2E con golden realmente falla cuando se retira
la protección que verifica.

### Protección retirada a propósito (`RN-FOR-07` / `MF-27`)

- **Rama de evidencia (NO INTEGRAR):** [`evidencia/e2e-rojo`](https://github.com/PINGESO-CIVIL/formularios/tree/evidencia/e2e-rojo)
- **Commit:** [`8be853c5`](https://github.com/PINGESO-CIVIL/formularios/commit/8be853c5554c032c46189b3fe5c5d948c9428f48) — `test: evidencia del e2e en rojo sin la guarda del envío (NO INTEGRAR)`
- **Run fallido en GitHub Actions:** [Job `calidad` en rojo (`46784892599`)](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46784892599/job/143132215839)
- **Golden contrastado:** [`apps/api/e2e/testdata/flujo_respuestas.golden.md`](../../apps/api/e2e/testdata/flujo_respuestas.golden.md)

En `apps/api/db/queries/respuestas.sql` (y su código generado por `sqlc` en
`apps/api/internal/repository/respuestas.sql.go`) se quitó únicamente la guarda
`AND estado = 'borrador'` de la consulta `EnviarRespuesta`:

```diff
--- a/apps/api/db/queries/respuestas.sql
+++ b/apps/api/db/queries/respuestas.sql
@@ -38,7 +38,9 @@ SET estado = 'enviada',
     hash_contenido = @hash_contenido,
     actualizado_en = @actualizado_en,
     enviada_en = @enviada_en
-WHERE id = @id AND estado = 'borrador';
+-- EVIDENCIA DEL DAS §9 (NO INTEGRAR): se quitó a propósito la guarda
+-- "AND estado = 'borrador'" para demostrar que el e2e con golden detecta el doble envío.
+WHERE id = @id;
```

### Resultado en rojo en GitHub Actions y en el E2E contra PostgreSQL 17.11 (`8be853c5`)

Al retirar la guarda `AND estado = 'borrador'`, la protección falla en dos capas:

1. **En GitHub Actions (`calidad` → `Run pnpm test:api`):** el pipeline se detiene de
   inmediato en `TestEnviosConcurrentesPostgreSQL`
   (`apps/api/internal/store/respuestas_test.go:220-222`) reportando `expected: 1 / actual: 10`
   envíos ganadores, `expected: 9 / actual: 0` rechazos `ErrConflictoEstado` y
   `expected: 1 / actual: 10` registros de auditoría, lo que bloquea la integración y omite
   el job `imagen`:

![Job calidad en rojo en GitHub Actions sobre el commit 8be853c5 fallando en TestEnviosConcurrentesPostgreSQL al retirar AND estado = 'borrador'](e2e-rojo-ci-hito-2.png)

2. **En el E2E contra el binario compilado (`TestE2EFlujoRespuestas`):** al ejecutar el
   escenario HTTP completo desde `8be853c5` contra PostgreSQL 17.11, fallan exactamente las
   tres verificaciones esperadas: los 10 envíos simultáneos devuelven `200×10` en lugar de
   `200×1, 409×9`, la auditoría acumula `12` filas en vez de `3` (10 envíos duplicados) y el
   reporte diverge del golden:

```text
=== RUN   TestE2EFlujoRespuestas
=== RUN   TestE2EFlujoRespuestas/America_Santiago
    flujo_respuestas_test.go:27:
        Error Trace: flujo_respuestas_test.go:175
        Error:       Not equal:
                     expected: map[int]int{200:1, 409:9}
                     actual  : map[int]int{200:10}
    flujo_respuestas_test.go:27:
        Error Trace: flujo_respuestas_test.go:208
        Error:       Not equal:
                     expected: int(3)
                     actual  : float64(12)
        Messages:    solo 1 crear + 1 editar + 1 enviar en auditoría
    flujo_respuestas_test.go:28:
        Error Trace: harness_test.go:323
        Messages:    el reporte difiere del golden testdata/flujo_respuestas.golden.md
```

Extracto exacto del diff del golden (`flujo_respuestas.golden.md`):

```diff
--- Expected (testdata/flujo_respuestas.golden.md)
+++ Actual (commit 8be853c5 sin AND estado = 'borrador')
@@ -19,3 +19,3 @@
 | 13 | Rechazar envío sin campo obligatorio (RN-FOR-06) | `POST /api/respuestas/R1/enviar` | 422 | errores en /datos/calificacion |
-| 14 | 10 envíos simultáneos (RN-FOR-07) | `POST /api/respuestas/R1/enviar` | 200×1, 409×9 | un solo envío gana |
+| 14 | 10 envíos simultáneos (RN-FOR-07) | `POST /api/respuestas/R1/enviar` | 200×10 | un solo envío gana |
 | 15 | Respuesta enviada con hash e instante de envío | `GET /api/respuestas/R1` | 200 | estado=enviada hash_contenido=true enviada_en=true |
@@ -29,4 +29,13 @@
 - enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)
+- enviar respuesta R1 (request_id=resp-e2e-env-NN)

-Total: 3. Los 9 inicios y los 9 envíos perdedores, los rechazos y los intentos ajenos no dejan registro.
+Total: 12. Los 9 inicios y los 9 envíos perdedores, los rechazos y los intentos ajenos no dejan registro.
```

### Contraparte en verde en `main` (`119d0b7`) en las tres zonas horarias

Con la guarda restaurada en `main`, ambos E2E (`flujo_formularios.golden.md` y
`flujo_respuestas.golden.md`) pasan en `America/Santiago`, `UTC` y `Pacific/Auckland`:

```text
=== RUN   TestE2EFlujoFormularios
=== RUN   TestE2EFlujoFormularios/America_Santiago
=== RUN   TestE2EFlujoFormularios/UTC
=== RUN   TestE2EFlujoFormularios/Pacific_Auckland
--- PASS: TestE2EFlujoFormularios (2.27s)
=== RUN   TestE2EFlujoRespuestas
=== RUN   TestE2EFlujoRespuestas/America_Santiago
=== RUN   TestE2EFlujoRespuestas/UTC
=== RUN   TestE2EFlujoRespuestas/Pacific_Auckland
--- PASS: TestE2EFlujoRespuestas (1.14s)
PASS
ok  github.com/PINGESO-CIVIL/formularios/apps/api/e2e 3.420s
```

---

## 2. Evidencia de funcionamiento real (Criterio 6)

Ejecución real del binario compilado `apps/api/cmd/api` (commit `119d0b7`) contra
PostgreSQL 17.11 migrado con `goose`, validando JWT RS256 mediante `AUTH_JWKS_URL`
(emisor local con los mismos claims que PT6: `iss=pingeso-identidad`, `aud=pingeso`)
con tres identidades:

| Actor de prueba | `sub`                                  | Permisos en JWT           |
| --------------- | -------------------------------------- | ------------------------- |
| `admin`         | `11111111-1111-4111-8111-111111111111` | `formularios:administrar` |
| `operador A`    | `a1111111-1111-4111-8111-111111111111` | `respuestas:operar`       |
| `operador B`    | `b2222222-2222-4222-8222-222222222222` | `respuestas:operar`       |

### 2.1 Operaciones exitosas que persisten en PostgreSQL (`201` y `200`)

1. **`POST /api/formularios`** (`admin`, `X-Request-Id: demo-h2-01`) → **`HTTP 201`**

```json
{
  "id": "c511cfb7-17d9-48ac-994f-e089f2f48dea",
  "codigo": "ficha-demo-h2",
  "nombre": "Ficha de Atención (Demo Hito 2)",
  "descripcion": "Formulario de demostración con validación RUT y calificación.",
  "categoria": "ficha",
  "etiquetas": [],
  "estado": "activo",
  "respuesta_unica": true,
  "creado_por": "11111111-1111-4111-8111-111111111111",
  "creado_en": "2026-12-16T14:15:54.746951045Z",
  "actualizado_en": "2026-12-16T14:15:54.746951045Z"
}
```

2. **`POST /api/formularios/{id}/versiones`** (`admin`, `X-Request-Id: demo-h2-02`) → **`HTTP 201`** (`version_id = 43397715-6744-4c6c-b39a-700a1cc5a2e6`, `numero = 1`, `estado = "borrador"`, esquema JSON Schema 2020-12 con `rut` formato `rut` y `calificacion` obligatoria 1..5).
3. **`POST /api/formularios/{id}/versiones/{vid}/publicar`** (`admin`, `X-Request-Id: demo-h2-03`) → **`HTTP 200`** (`estado = "publicada"`, `publicada_por = 11111111-1111-4111-8111-111111111111`).
4. **`POST /api/respuestas`** (`operador A`, `X-Request-Id: demo-h2-04`) → **`HTTP 201`** (`respuesta_id = c1b061d1-bc6f-4f21-9dbf-180c1669e3b9`, `estado = "borrador"`, `sujeto_tipo = "atencion"`, `sujeto_id = "AT-2026-01"`).
5. **`POST /api/respuestas/{rid}/enviar`** (`operador A`, `X-Request-Id: demo-h2-10`, con RUT válido `12.345.678-5` y `calificacion: 5`) → **`HTTP 200`**:

```json
{
  "id": "c1b061d1-bc6f-4f21-9dbf-180c1669e3b9",
  "formulario_id": "c511cfb7-17d9-48ac-994f-e089f2f48dea",
  "version_id": "43397715-6744-4c6c-b39a-700a1cc5a2e6",
  "estado": "enviada",
  "sujeto_tipo": "atencion",
  "sujeto_id": "AT-2026-01",
  "datos": {
    "calificacion": 5,
    "comentario": "Dato confidencial de ejemplo (no debe aparecer en logs)",
    "rut": "12.345.678-5"
  },
  "hash_contenido": "sha256:b0adfa353b4cf0b8c5174cf1489fadb35f085958ed383c672ba92345a8425487",
  "creado_por": "a1111111-1111-4111-8111-111111111111",
  "creado_en": "2026-12-16T14:15:54.813568Z",
  "actualizado_en": "2026-12-16T14:15:54.83227Z",
  "enviada_en": "2026-12-16T14:15:54.83227Z"
}
```

### 2.2 Verificación directa en PostgreSQL (`SELECT` de negocio y `auditoria` por `request_id`)

Consulta directa mediante `psql` dentro del contenedor PostgreSQL 17.11 después de
ejecutar las 11 peticiones (5 mutaciones válidas y 6 rechazos):

```sql
SELECT id, codigo, nombre, estado, respuesta_unica, creado_por
FROM formularios;
```

```text
                  id                  |    codigo     |             nombre              | estado | respuesta_unica |              creado_por
--------------------------------------+---------------+---------------------------------+--------+-----------------+--------------------------------------
 c511cfb7-17d9-48ac-994f-e089f2f48dea | ficha-demo-h2 | Ficha de Atención (Demo Hito 2) | activo | t               | 11111111-1111-4111-8111-111111111111
(1 row)
```

```sql
SELECT id, formulario_id, version_id, estado, sujeto_tipo, sujeto_id, creado_por,
       left(hash_contenido, 24) || '...' AS hash_contenido, enviada_en
FROM respuestas;
```

```text
                  id                  |            formulario_id             |              version_id              | estado  | sujeto_tipo | sujeto_id  |              creado_por              |       hash_contenido        |          enviada_en
--------------------------------------+--------------------------------------+--------------------------------------+---------+-------------+------------+--------------------------------------+-----------------------------+------------------------------
 c1b061d1-bc6f-4f21-9dbf-180c1669e3b9 | c511cfb7-17d9-48ac-994f-e089f2f48dea | 43397715-6744-4c6c-b39a-700a1cc5a2e6 | enviada | atencion    | AT-2026-01 | a1111111-1111-4111-8111-111111111111 | sha256:b0adfa353b4cf0b8c... | 2026-12-16 14:15:54.83227+00
(1 row)
```

```sql
SELECT id, actor_id, accion, recurso, recurso_id, request_id, ocurrido_en
FROM auditoria
ORDER BY id;
```

```text
 id |               actor_id               |  accion  |  recurso   |              recurso_id              | request_id |          ocurrido_en
----+--------------------------------------+----------+------------+--------------------------------------+------------+-------------------------------
  1 | 11111111-1111-4111-8111-111111111111 | crear    | formulario | c511cfb7-17d9-48ac-994f-e089f2f48dea | demo-h2-01 | 2026-12-16 14:15:54.748459+00
  2 | 11111111-1111-4111-8111-111111111111 | crear    | version    | 43397715-6744-4c6c-b39a-700a1cc5a2e6 | demo-h2-02 | 2026-12-16 14:15:54.799343+00
  3 | 11111111-1111-4111-8111-111111111111 | publicar | version    | 43397715-6744-4c6c-b39a-700a1cc5a2e6 | demo-h2-03 | 2026-12-16 14:15:54.808175+00
  4 | a1111111-1111-4111-8111-111111111111 | crear    | respuesta  | c1b061d1-bc6f-4f21-9dbf-180c1669e3b9 | demo-h2-04 | 2026-12-16 14:15:54.8163+00
  5 | a1111111-1111-4111-8111-111111111111 | enviar   | respuesta  | c1b061d1-bc6f-4f21-9dbf-180c1669e3b9 | demo-h2-10 | 2026-12-16 14:15:54.833377+00
(5 rows)
```

Correlación explícita de negocio y auditoría por `recurso_id` y `request_id`:

```sql
SELECT r.id AS respuesta_id, r.estado, r.sujeto_id, a.accion, a.actor_id, a.request_id
FROM respuestas r
JOIN auditoria a ON a.recurso = 'respuesta' AND a.recurso_id = r.id
ORDER BY a.id;
```

```text
             respuesta_id             | estado  | sujeto_id  | accion |               actor_id               | request_id
--------------------------------------+---------+------------+--------+--------------------------------------+------------
 c1b061d1-bc6f-4f21-9dbf-180c1669e3b9 | enviada | AT-2026-01 | crear  | a1111111-1111-4111-8111-111111111111 | demo-h2-04
 c1b061d1-bc6f-4f21-9dbf-180c1669e3b9 | enviada | AT-2026-01 | enviar | a1111111-1111-4111-8111-111111111111 | demo-h2-10
(2 rows)
```

> Las 6 peticiones rechazadas (`demo-h2-05`..`09` y `demo-h2-11`) dejaron **0 filas** en
> `auditoria` (`MF-29`), y ninguna fila de `auditoria` almacena el cuerpo de `datos` (`MF-40`).

### 2.3 Rechazos `403 Forbidden` por permiso (`MF-12`) y propiedad (`MF-14`)

- **Rechazo por falta de permiso (`MF-12`):** `operador A` (`respuestas:operar`, sin `formularios:administrar`) intenta `POST /api/formularios` (`X-Request-Id: demo-h2-06`) → **`HTTP 403`** (`Content-Type: application/problem+json`):

```json
{
  "title": "Forbidden",
  "status": 403,
  "detail": "No tiene permisos suficientes para realizar esta operación."
}
```

- **Rechazo por acceso cruzado / BOLA (`MF-14`):** `operador B` (tiene `respuestas:operar`, pero distinto `sub`) intenta `GET` (`demo-h2-07`) y `PUT` (`demo-h2-08`) sobre la respuesta de `operador A` → **`HTTP 403`** (`Content-Type: application/problem+json`):

```json
{
  "title": "Forbidden",
  "status": 403,
  "detail": "No tiene permiso para acceder a esta respuesta."
}
```

### 2.4 Errores bien manejados en RFC 9457 (`422` y `409`, sin trazas ni SQL)

- **Validación de formato `rut` por campo (`MF-25`, `RN-FOR-06`):** `operador A` envía `PUT /api/respuestas/{rid}` con `"rut": "12345678-0"` (`X-Request-Id: demo-h2-05`) → **`HTTP 422`** (`Content-Type: application/problem+json`):

```json
{
  "title": "Unprocessable Entity",
  "status": 422,
  "detail": "Los datos de la respuesta no cumplen el esquema del formulario.",
  "errors": [
    {
      "message": "Debe ser un RUT válido, con guion y dígito verificador (por ejemplo, 12.345.678-5).",
      "location": "/datos/rut"
    }
  ]
}
```

- **Inmutabilidad de versión publicada (`MF-20`, `RN-FOR-01`):** `admin` intenta `PUT /api/formularios/{id}/versiones/{vid}` tras publicar (`X-Request-Id: demo-h2-09`) → **`HTTP 409`** (`Content-Type: application/problem+json`):

```json
{
  "title": "Conflict",
  "status": 409,
  "detail": "La versión ya fue publicada y no puede modificarse."
}
```

- **Inmutabilidad de respuesta enviada (`MF-26`, `RN-FOR-04`):** `operador A` intenta `PUT /api/respuestas/{rid}` tras enviar (`X-Request-Id: demo-h2-11`) → **`HTTP 409`** (`Content-Type: application/problem+json`):

```json
{
  "title": "Conflict",
  "status": 409,
  "detail": "La respuesta ya fue enviada y no puede modificarse."
}
```

### 2.5 Logs estructurados JSON (`log/slog`, `MF-40`)

Salida real por `stdout` del binario `cmd/api` (extracto correlacionado por `request_id`):

```json
{"time":"2026-12-16T11:15:54.786214962-03:00","level":"INFO","msg":"petición atendida","servicio":"formularios","version":"dev","request_id":"demo-h2-01","metodo":"POST","ruta":"/api/formularios","estado":201,"duracion_ms":40}
{"time":"2026-12-16T11:15:54.819201697-03:00","level":"INFO","msg":"petición atendida","servicio":"formularios","version":"dev","request_id":"demo-h2-04","metodo":"POST","ruta":"/api/respuestas","estado":201,"duracion_ms":7}
{"time":"2026-12-16T11:15:54.823665236-03:00","level":"INFO","msg":"petición atendida","servicio":"formularios","version":"dev","request_id":"demo-h2-05","metodo":"PUT","ruta":"/api/respuestas/c1b061d1-bc6f-4f21-9dbf-180c1669e3b9","estado":422,"duracion_ms":3}
{"time":"2026-12-16T11:15:54.824531755-03:00","level":"INFO","msg":"petición atendida","servicio":"formularios","version":"dev","request_id":"demo-h2-06","metodo":"POST","ruta":"/api/formularios","estado":403,"duracion_ms":0}
{"time":"2026-12-16T11:15:54.825879796-03:00","level":"INFO","msg":"petición atendida","servicio":"formularios","version":"dev","request_id":"demo-h2-07","metodo":"GET","ruta":"/api/respuestas/c1b061d1-bc6f-4f21-9dbf-180c1669e3b9","estado":403,"duracion_ms":0}
{"time":"2026-12-16T11:15:54.835797286-03:00","level":"INFO","msg":"petición atendida","servicio":"formularios","version":"dev","request_id":"demo-h2-10","metodo":"POST","ruta":"/api/respuestas/c1b061d1-bc6f-4f21-9dbf-180c1669e3b9/enviar","estado":200,"duracion_ms":6}
```

Verificación automática sobre toda la salida del proceso: **0 apariciones** del texto
centinela `"Dato confidencial"` y **0 apariciones** de tokens JWT (`eyJ...`).

### 2.6 Comandos cortos para repetir la verificación en vivo (o sacar capturas de terminal)

```sh
# 1. Mostrar repositorio y commit exacto en pantalla (Criterio 6)
git remote -v && git rev-parse --short HEAD && git describe --tags --always

# 2. Levantar el stack completo con datos de ejemplo en PostgreSQL
docker compose --profile dev up -d --build
curl -i http://127.0.0.1:5141/readyz

# 3. Inspeccionar persistencia real y auditoría en PostgreSQL
docker compose exec postgres psql -U formularios -d formularios -c \
  "SELECT id, codigo, nombre, estado FROM formularios;" -c \
  "SELECT actor_id, accion, recurso, recurso_id, request_id, ocurrido_en FROM auditoria ORDER BY id;"
```

---

## 3. Contenido de la lámina de estado transparente (Criterio 7)

Material listo para proyectar en una sola lámina (transparente entre lo completo, lo mock,
los bloqueos con otros grupos y el plan concreto hacia el Hito 3).

### Estado actual del Hito 2

| Área                                               | Estado       | Detalle verificable                                                                                                                                                                                                                                                                                                                                                                                               |
| -------------------------------------------------- | ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Contrato OpenAPI 3.1 + arquitectura en capas       | **Completo** | Huma + `pnpm codegen` + `oasdiff breaking`; separación `api → service → store` verificada por `TestLimitesDeCapas`.                                                                                                                                                                                                                                                                                               |
| Persistencia real PostgreSQL 17.11 + auditoría     | **Completo** | Migraciones `goose`, consultas `sqlc`, auditoría transaccional (`MF-29`), inmutabilidad y concurrencia atómica (`MF-20`, `MF-22`, `MF-26`, `MF-27`, `MF-33`).                                                                                                                                                                                                                                                     |
| Validación de esquemas y seguridad                 | **Completo** | JSON Schema 2020-12 + formato `rut` + `esquema_ui` (`MF-25`, `MF-28`), JWT RS256 por JWKS (`MF-10`..`MF-14`), matriz `acceso_test.go`, RFC 9457 sin detalles internos (`MF-41`) y Go `1.26.12` (PR #83).                                                                                                                                                                                                          |
| Microcomponentes React                             | **Completo** | Renderizador, `listado-formularios`, `editor-version` y `listado-respuestas` integrados en `main` (PR #79), sin imports cruzados ni `localStorage`.                                                                                                                                                                                                                                                               |
| Pruebas E2E y modos de falla                       | **Completo** | 2 suites E2E con goldens en 3 zonas horarias + `TestE2EConsultaLentaSeCancela` + evidencia en rojo (`8be853c5` en CI y E2E). Con PR #84 (`974174e`) el **100 % de los `MF-*` está en `P`**, con `MaxBodyBytes` (256 KiB) en respuestas y nota de `Idempotency-Key`.                                                                                                                                               |
| Calidad y seguridad (SonarQube / Trivy / Gitleaks) | **Completo** | Quality Gate DAS en verde sobre tag `hito-2` (`f22f267`: 0 bugs, 0 vulns, 1,56 % dup., 68,1 % nuevo en [`sonarqube-hito-2.md`](sonarqube-hito-2.md)) y en `main` (`974174e` + `8ddd8ee`: 68,5 % nuevo, 1,44 % dup., **80,6 % cobertura global ampliada** en [`cobertura-main.md`](cobertura-main.md)). Trivy, Gitleaks, bloqueo de `lefthook` y `main` protegida en [`seguridad-hito-2.md`](seguridad-hito-2.md). |

### Integrado vs mock

| Dependencia / consumidor       | Estado en Hito 2                                                                                                                                                                                                    | Qué cambia para Hito 3                                                                                                                                                                      |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`usuarios-roles` (PT6)**     | **Contrato y validador JWKS reales integrados** (`contracts/externos/usuarios-roles.yaml` `0.2.0` + `AUTH_JWKS_URL`). En E2E y demo local se usa un emisor RS256 compatible y Prism mock (`:4010`) para el cliente. | Solo cambiar `AUTH_JWKS_URL` a la instancia real de PT6 en `compose.integracion.yaml` (**0 cambios de código** para validar tokens reales) y agregar `contrato_test.go` y `fallas_test.go`. |
| **Frontend (`apps/web`)**      | En desarrollo local corre con `VITE_MOCKS=true` (MSW); contra la API real usa cookie `sesion` `HttpOnly`.                                                                                                           | Construir imagen con `VITE_MOCKS=false` y probar el flujo completo contra API + PT6 reales.                                                                                                 |
| **Tercer servicio (TO / PT1)** | Sin acoplamiento aún; ya implementamos `codigo` y `respuesta_unica` solicitados por TO (`migración 00002`).                                                                                                         | Acordar operación e imagen publicada para el flujo de 3 servicios (`PT6 → formularios → TO/PT1`).                                                                                           |

### Bloqueos concretos con otros grupos

1. **PT6 (`usuarios-roles`):** incorporación oficial de `formularios:administrar`, `respuestas:operar` y `respuestas:administrar` al catálogo de permisos de PT6 ([`preguntas-abiertas.md` #3](../preguntas-abiertas.md)) e imágenes públicas en GHCR para `compose.integracion.yaml`. Mitigación activa: hoy se asignan como permisos externos en roles o `permisos_extra` en `/api/dev/tokens`.
2. **Tercer servicio (TO o PT1):** confirmar qué operación nuestra consumirá y la URL de su imagen publicada antes del **23 de diciembre** (si no responde, escalar al ayudante ese mismo día).
3. **Documento de componentes:** confirmar nombre oficial del servicio, puerto `N` y alcance futuro con PT7 (adjuntos/firmas) ([`preguntas-abiertas.md` #4 y #6](../preguntas-abiertas.md)).

### Plan concreto hacia el Hito 3 (entrega: viernes 8 de enero de 2027)

- **16 – 18 dic:** cerrar acuerdos comunes, publicar imágenes públicas en `ghcr.io/pingeso-civil/*` (Diego), actualizar contrato PT6 y modos de falla entre servicios `MF-50..` (María), y abrir issue con el tercer servicio (Francisca).
- **19 – 30 dic (3 bloques en paralelo):** `compose.integracion.yaml` + job `integracion` + `oasdiff` contra `hito-2` (Diego); propagación de `X-Request-Id` al JWKS, `contrato_test.go` y `fallas_test.go` con PT6 caído (María); frontend con `VITE_MOCKS=false`, `flujo_test.go` de 3 servicios y `docs/demo-hito-3.md` (Francisca).
- **4 – 8 ene:** juntar los tres bloques en `compose.integracion.yaml` (4 ene), capturar trazabilidad de un `request_id` en los 3 servicios (5 ene), congelar `main` con SonarQube/Trivy/Gitleaks y 4 jobs en verde (6 ene), ensayar demo con PT6 caído (7 ene) y publicar release `hito-3` (8 ene).

---

## 4. Guion cronometrado de presentación (≤ 10 minutos, Criterio 8)

Tiempo objetivo: **9 min 00 s** (deja **1 min 00 s de margen** frente al tope de 10 minutos).

| Bloque                                                 |    Tiempo     | Duración | Orador sugerido | Pantalla / evidencia                                                                                                                                                                                                                    | Mensaje clave                                                                                                                                                                                                                                                  |
| ------------------------------------------------------ | :-----------: | :------: | :-------------: | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **1. Contexto, contrato y arquitectura (C1)**          | `0:00 – 1:15` |   75 s   |      Diego      | Repo `PINGESO-CIVIL/formularios` (`main` protegida), `contracts/openapi.yaml`, `arquitectura_test.go` y captura [`lefthook-gitleaks-hito-2.png`](lefthook-gitleaks-hito-2.png).                                                         | Qué hace y qué NO hace PT4 (dueño único por dato), API-first con Huma + `oasdiff`, capas estrictas `api → service → store` y hook local bloqueando secretos.                                                                                                   |
| **2. Lógica real, persistencia y seguridad (C2 y C3)** | `1:15 – 2:45` |   90 s   |      María      | [`docs/modos-de-falla.md`](../modos-de-falla.md) (100 % `MF-*` en `P`, nota `Idempotency-Key`), `acceso_test.go` y migraciones `00001`/`00002`.                                                                                         | Persistencia real PostgreSQL 17.11 (`goose`/`sqlc`), auditoría en la misma transacción, JWT RS256 vía `AUTH_JWKS_URL`, permisos en `x-permiso`, propiedad `MF-14`, RFC 9457 sin fugas (`MF-41`), plazo 5 s (`MF-06`) y `esquema_ui` (`MF-32`).                 |
| **3. E2E con goldens y _run en rojo_ (C4)**            | `2:45 – 4:15` |   90 s   |      María      | `flujo_respuestas.golden.md`, commit `evidencia/e2e-rojo` (`8be853c5`), [`e2e-rojo-ci-hito-2.png`](e2e-rojo-ci-hito-2.png) y diff de la sección 1 (`200×10` y 12 auditorías).                                                           | Binario real `cmd/api` contra PostgreSQL real en 3 `TZ` (`America/Santiago`, `UTC`, `Pacific/Auckland`). Al quitar `AND estado = 'borrador'`, fallan CI (`TestEnviosConcurrentesPostgreSQL`) y el golden (`200×10` y 12 auditorías).                           |
| **4. Calidad y seguridad automatizadas (C5)**          | `4:15 – 5:30` |   75 s   |      Diego      | [`sonarqube-hito-2.md`](sonarqube-hito-2.md) (`f22f267`), [`cobertura-main.md`](cobertura-main.md) (`80,6 %`), [`seguridad-hito-2.md`](seguridad-hito-2.md) (Trivy + Gitleaks) y release `hito-2` con `openapi.yaml` + SBOMs.           | Tag `hito-2`: 0 bugs, 0 vulns, 1,56 % dup., 68,1 % nuevo; en `main`: 1,44 % dup., 68,5 % nuevo y **80,6 % cobertura global ampliada**; 0 HIGH/CRITICAL con fix en Trivy (`fs`, `api:ci`, `web:ci`) y 0 hallazgos en Gitleaks.                                  |
| **5. Funcionamiento real (C6)**                        | `5:30 – 7:45` |  135 s   |    Francisca    | Terminal en vivo o respaldo de la sección 2 (repo + commit): `POST` `201`/`200`, `psql` `SELECT` (`formularios`, `respuestas`, `auditoria` por `request_id`), `403` (`MF-12`/`MF-14`), `422` `/datos/rut` y `409` RFC 9457 + logs JSON. | Demostrar extremo a extremo que el dato persiste en PostgreSQL con su fila de auditoría correlacionada por `request_id`, que los rechazos `403`/`422`/`409` responden en RFC 9457 sin ensuciar `auditoria` y que los logs JSON nunca registran cuerpos ni JWT. |
| **6. Estado transparente y plan Hito 3 (C7)**          | `7:45 – 9:00` |   75 s   |    Francisca    | Lámina de estado de la sección 3 (Hito 2 al 100 %, integrado vs mock, bloqueos con PT6 y tercer servicio, calendario al 8 de enero).                                                                                                    | Transparencia total: Hito 2 cerrado con 100 % `MF-*` en `P` y métricas actualizadas; distinción entre contrato/JWKS real y emisor local, bloqueos concretos con PT6 y TO/PT1, y hoja de ruta en 3 bloques paralelos hasta el 8 de enero.                       |

### Checklist de preparación (5 minutos antes de exponer)

Abrir en orden de izquierda a derecha en el navegador y la terminal (no buscar enlaces
durante los 10 minutos):

- [ ] Pestaña 1: [`PINGESO-CIVIL/formularios`](https://github.com/PINGESO-CIVIL/formularios) en `main` (`cb1ee37`, protección de rama visible).
- [ ] Pestaña 2: [Release `hito-2`](https://github.com/PINGESO-CIVIL/formularios/releases/tag/hito-2) con `openapi.yaml`, `sbom-api.cdx.json`, `sbom-web.cdx.json` y enlace a SonarQube + [Issue #31](https://github.com/PINGESO-CIVIL/formularios/issues/31).
- [ ] Pestaña 3: [`seguridad-hito-2.md`](seguridad-hito-2.md) y runs en verde de CI ([`46794414052`](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46794414052) en `f22f267` y [`50079334673`](https://github.com/PINGESO-CIVIL/formularios/actions/runs/50079334673) en `974174e`), con `seguridad-ci-hito-2.png` y `lefthook-gitleaks-hito-2.png`.
- [ ] Pestaña 4: [`sonarqube-hito-2.md`](sonarqube-hito-2.md) (`f22f267`) y [`cobertura-main.md`](cobertura-main.md) (`974174e` + `80,6 %` global ampliada).
- [ ] Pestaña 5: Commit [`8be853c5`](https://github.com/PINGESO-CIVIL/formularios/commit/8be853c5554c032c46189b3fe5c5d948c9428f48) (`evidencia/e2e-rojo`), [run fallido `46784892599`](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46784892599/job/143132215839), captura [`e2e-rojo-ci-hito-2.png`](e2e-rojo-ci-hito-2.png) y la sección 1 de este documento.
- [ ] Pestaña 6 / Terminal: evidencia de la sección 2 (repo + commit, `SELECT` en PostgreSQL, `403`, `422`/`409` RFC 9457 y logs JSON).
- [ ] Pestaña 7: Lámina de estado transparente y plan Hito 3 (sección 3).

### Respuestas breves ante preguntas probables (≤ 30 s)

- **¿Por qué usaron un JWKS local en vez de PT6 en los E2E y la demo?**
  El código de validación es exactamente el mismo: la API solo lee `AUTH_JWKS_URL`, que en
  Compose apunta por defecto a PT6 (`:5161/.well-known/jwks.json`). Pasar a PT6 real cambia
  una variable de entorno y cero líneas de código. El emisor RS256 local firma con los mismos
  claims (`iss=pingeso-identidad`, `aud=pingeso`, `sub`, `permisos`) y permite además probar
  tokens alterados, expirados o `HS256` que PT6 no emite (`MF-10`, `MF-11`), sin romper el
  determinismo del CI.
- **¿Por qué no usan `Idempotency-Key`?**
  El DAS lo pide en operaciones que cambian datos de otro servicio o manejan cupos/pagos.
  `formularios` no escribe en ningún otro servicio (solo lee el JWKS de PT6), y sus propias
  mutaciones críticas ya son seguras ante reintentos: `POST /archivar` es idempotente,
  `RN-FOR-02` impide dos borradores con índice único parcial, `RN-FOR-07` serializa el envío
  con `WHERE estado = 'borrador'` y `RN-FOR-12` evita respuestas duplicadas por sujeto.
- **¿Qué ocurre si PT6 cae mientras `formularios` está operando?**
  `keyfunc/v3` cachea las llaves públicas en memoria y limita cada descarga a 5 s; si necesita
  una llave que no tiene y PT6 no contesta, falla cerrado devolviendo `503` en RFC 9457
  (`MF-04`). `/readyz` depende solo de nuestra base PostgreSQL.
