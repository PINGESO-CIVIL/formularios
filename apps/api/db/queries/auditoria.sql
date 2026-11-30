-- Auditoría propia del servicio (DAS §8): quién, qué y cuándo. Se escribe en la misma
-- transacción que el cambio y nunca guarda el contenido de las respuestas.

-- name: RegistrarAuditoria :exec
INSERT INTO auditoria (actor_id, accion, recurso, recurso_id, request_id, ocurrido_en)
VALUES (@actor_id, @accion, @recurso, @recurso_id, sqlc.narg('request_id'), @ocurrido_en);

-- name: ListarAuditoria :many
-- Consulta paginada (RF-FOR-13), lo más reciente primero. El id interno (bigint) solo
-- desempata el orden: no se expone en la API.
SELECT actor_id, accion, recurso, recurso_id, request_id, ocurrido_en
FROM auditoria
WHERE (sqlc.narg('recurso')::text IS NULL OR recurso = sqlc.narg('recurso'))
  AND (sqlc.narg('recurso_id')::uuid IS NULL OR recurso_id = sqlc.narg('recurso_id'))
  AND (sqlc.narg('actor_id')::uuid IS NULL OR actor_id = sqlc.narg('actor_id'))
  AND (sqlc.narg('accion')::text IS NULL OR accion = sqlc.narg('accion'))
ORDER BY ocurrido_en DESC, id DESC
LIMIT @limite OFFSET @desplazamiento;

-- name: ContarAuditoria :one
SELECT count(*)
FROM auditoria
WHERE (sqlc.narg('recurso')::text IS NULL OR recurso = sqlc.narg('recurso'))
  AND (sqlc.narg('recurso_id')::uuid IS NULL OR recurso_id = sqlc.narg('recurso_id'))
  AND (sqlc.narg('actor_id')::uuid IS NULL OR actor_id = sqlc.narg('actor_id'))
  AND (sqlc.narg('accion')::text IS NULL OR accion = sqlc.narg('accion'));
