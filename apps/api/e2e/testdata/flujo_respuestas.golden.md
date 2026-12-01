# E2E: respuestas contra PostgreSQL real

Generado por `apps/api/e2e`. No editar a mano: `go test ./e2e/ -run TestE2E -actualizar`.

| # | Paso | Petición | Estado | Resultado |
| --- | --- | --- | --- | --- |
| 1 | Sin datos simulados (respuestas:administrar ve todo) | `GET /api/respuestas` | 200 | total=0 |
| 2 | Crear formulario de respuesta única | `POST /api/formularios` | 201 | id=F1 respuesta_unica=true |
| 3 | Crear borrador con esquema 2020-12 (incluye rut) | `POST /api/formularios/F1/versiones` | 201 | id=V1 estado=borrador |
| 4 | Rechazar respuesta sobre versión en borrador (RN-FOR-05) | `POST /api/respuestas` | 409 | Solo se puede responder sobre una versión publicada de un formulario activo. |
| 5 | Publicar la versión | `POST /api/formularios/F1/versiones/V1/publicar` | 200 | estado=publicada |
| 6 | 10 inicios simultáneos del mismo usuario y sujeto (RN-FOR-12) | `POST /api/respuestas` | 201×1, 409×9 | una sola respuesta por sujeto |
| 7 | Listar mis respuestas | `GET /api/respuestas` | 200 | total=1 primero=R1 |
| 8 | Rechazar borrador con RUT inválido (validación parcial) | `PUT /api/respuestas/R1` | 422 | errores en /datos/rut |
| 9 | Guardar borrador parcial sin obligatorios completos | `PUT /api/respuestas/R1` | 200 | estado=borrador |
| 10 | Otro operador no lee, edita ni envía la respuesta ajena (RN-FOR-09) | `GET/PUT/POST /api/respuestas/R1` | 403×3 | solo el autor |
| 11 | El otro operador no ve respuestas ajenas en el listado | `GET /api/respuestas` | 200 | total=0 |
| 12 | respuestas:administrar lee cualquier respuesta | `GET /api/respuestas/R1` | 200 | id=R1 |
| 13 | Rechazar envío sin campo obligatorio (RN-FOR-06) | `POST /api/respuestas/R1/enviar` | 422 | errores en /datos/calificacion |
| 14 | 10 envíos simultáneos (RN-FOR-07) | `POST /api/respuestas/R1/enviar` | 200×1, 409×9 | un solo envío gana |
| 15 | Respuesta enviada con hash e instante de envío | `GET /api/respuestas/R1` | 200 | estado=enviada hash_contenido=true enviada_en=true |
| 16 | Una respuesta enviada no se edita ni se reenvía (RN-FOR-04) | `PUT/POST /api/respuestas/R1` | 409×2 | inmutable |
| 17 | Formulario archivado no acepta respuestas nuevas (RN-FOR-05) | `POST /api/respuestas` | 409 | tras archivar F1 |

## Auditoría de respuestas en orden cronológico

- crear respuesta R1 (request_id=resp-e2e-ini-NN)
- editar respuesta R1 (request_id=resp-e2e-08)
- enviar respuesta R1 (request_id=resp-e2e-env-NN)

Total: 3. Los 9 inicios y los 9 envíos perdedores, los rechazos y los intentos ajenos no dejan registro.

## Logs y auditoría

- Sin el contenido de las respuestas, con `request_id` propagado.
