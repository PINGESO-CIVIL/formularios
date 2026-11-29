-- Auditoría propia del servicio (DAS §8): quién, qué y cuándo. Se escribe en la misma
-- transacción que el cambio y nunca guarda el contenido de las respuestas.

-- name: RegistrarAuditoria :exec
INSERT INTO auditoria (actor_id, accion, recurso, recurso_id, request_id, ocurrido_en)
VALUES (@actor_id, @accion, @recurso, @recurso_id, sqlc.narg('request_id'), @ocurrido_en);
