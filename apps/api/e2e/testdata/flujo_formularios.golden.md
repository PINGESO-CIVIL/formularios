# E2E: formularios y versiones contra PostgreSQL real

Generado por `apps/api/e2e`. No editar a mano: `go test ./e2e/ -run TestE2E -actualizar`.

| # | Paso | Petición | Estado | Resultado |
| --- | --- | --- | --- | --- |
| 1 | PostgreSQL disponible | `GET /readyz` | 200 | checks.postgres=ok |
| 2 | Crear formulario con código | `POST /api/formularios` | 201 | id=F1 estado=activo codigo=encuesta-e2e respuesta_unica=true |
| 3 | Rechazar código repetido | `POST /api/formularios` | 409 | Ya existe un formulario con ese código. |
| 4 | Rechazar entrada inválida en el contrato | `POST /api/formularios` | 422 | errores en body.codigo, body.nombre |
| 5 | Buscar por código | `GET /api/formularios?codigo=encuesta-e2e` | 200 | total=1 primero=F1 |
| 6 | Crear borrador | `POST /api/formularios/F1/versiones` | 201 | id=V1 numero=1 estado=borrador |
| 7 | Rechazar segundo borrador (RN-FOR-02) | `POST /api/formularios/F1/versiones` | 409 | El formulario ya tiene una versión en borrador; edítela o publíquela primero. |
| 8 | Editar borrador | `PUT /api/formularios/F1/versiones/V1` | 200 | campos=correo,nombre notas=Agrega correo. |
| 9 | Rechazar esquema cuya raíz no es objeto | `PUT /api/formularios/F1/versiones/V1` | 422 | errores en /esquema/type |
| 10 | Rechazar $ref externo: el servidor no descarga esquemas (MF-28) | `PUT /api/formularios/F1/versiones/V1` | 422 | errores en /esquema |
| 11 | Rechazar esquema que no cumple JSON Schema 2020-12 | `PUT /api/formularios/F1/versiones/V1` | 422 | errores en /esquema/properties/x/type, /esquema/properties/x/type |
| 12 | 10 publicaciones simultáneas (RN-FOR-01) | `POST /api/formularios/F1/versiones/V1/publicar` | 200×1, 409×9 | una sola gana |
| 13 | Rechazar edición de versión publicada (RN-FOR-01) | `PUT /api/formularios/F1/versiones/V1` | 409 | La versión ya fue publicada y no puede modificarse. |
| 14 | Versión vigente | `GET /api/formularios/F1` | 200 | version_vigente=V1 numero=1 |
| 15 | Nuevo borrador copia la última versión | `POST /api/formularios/F1/versiones` | 201 | id=V2 numero=2 campos=correo,nombre |
| 16 | Listar versiones | `GET /api/formularios/F1/versiones` | 200 | total=2 numeros=2,1 |
| 17 | Crear formulario sin código | `POST /api/formularios` | 201 | id=F2 respuesta_unica=false |
| 18 | 20 borradores simultáneos (RN-FOR-02) | `POST /api/formularios/F2/versiones` | 201×1, 409×19 | uno solo se crea |
| 19 | Modificar metadatos | `PATCH /api/formularios/F1` | 200 | nombre=Encuesta e2e 2026 respuesta_unica=false codigo=encuesta-e2e |
| 20 | Archivar | `POST /api/formularios/F1/archivar` | 200 | estado=archivado |
| 21 | Archivar de nuevo es idempotente | `POST /api/formularios/F1/archivar` | 200 | estado=archivado |
| 22 | Rechazar cambios en formulario archivado | `PUT /api/formularios/F1/versiones/V2` | 409 | El formulario está archivado y no admite cambios. |
| 23 | Formulario inexistente | `GET /api/formularios/{uuid}` | 404 | El formulario solicitado no existe. |
| 24 | Auditoría del formulario | `GET /api/auditoria?recurso_id=F1` | 200 | total=3 |

## Auditoría en orden cronológico

- crear formulario F1 (request_id=e2e-01)
- crear version V1 (request_id=e2e-04)
- editar version V1 (request_id=e2e-06)
- publicar version V1 (request_id=e2e-publicar-NN)
- crear version V2 (request_id=e2e-11)
- crear formulario F2 (request_id=e2e-12)
- crear version V3 (request_id=e2e-borrador-NN)
- actualizar formulario F1 (request_id=e2e-13)
- archivar formulario F1 (request_id=e2e-14)

Total de registros: 9. Uno por cambio exitoso: los rechazos, los 9 perdedores de la carrera 1, los 19 de la carrera 2 y el segundo archivado no dejan registro.

## Logs

- JSON con `request_id` propagado y sin el contenido de los esquemas.
