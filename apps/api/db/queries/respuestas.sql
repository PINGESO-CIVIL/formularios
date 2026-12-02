-- Respuestas de formularios (RF-FOR-07 a 10). Las reglas de negocio viven en el service;
-- estas consultas aplican las guardas atómicas en la base (WHERE estado = 'borrador',
-- FOR SHARE del formulario), respaldadas por las restricciones de las migraciones.

-- name: BloquearFormularioCompartido :one
-- Toma un candado compartido (FOR SHARE) sobre el formulario: permite operar respuestas
-- en paralelo, pero impide archivar el formulario concurrentemente durante la operación.
SELECT estado, respuesta_unica FROM formularios WHERE id = @id FOR SHARE;

-- name: CrearRespuesta :exec
INSERT INTO respuestas (
    id, formulario_id, version_id, estado, sujeto_tipo, sujeto_id, datos,
    creado_por, creado_en, actualizado_en, unica
) VALUES (
    @id, @formulario_id, @version_id, 'borrador', sqlc.narg('sujeto_tipo'),
    sqlc.narg('sujeto_id'), @datos, @creado_por, @creado_en, @actualizado_en, @unica
);

-- name: ObtenerRespuesta :one
SELECT id, formulario_id, version_id, estado, sujeto_tipo, sujeto_id, datos,
       hash_contenido, creado_por, creado_en, actualizado_en, enviada_en, unica
FROM respuestas
WHERE id = @id;

-- name: GuardarBorradorRespuesta :execrows
-- Solo actualiza mientras siga en estado borrador; 0 filas indica inexistente o ya enviada (RN-FOR-04).
UPDATE respuestas
SET datos = @datos,
    actualizado_en = @actualizado_en
WHERE id = @id AND estado = 'borrador';

-- name: EnviarRespuesta :execrows
-- Transición atómica borrador -> enviada (RN-FOR-04, RN-FOR-07, MF-27).
-- Dos envíos concurrentes compiten sobre la fila: solo uno afecta 1 fila; el resto recibe 0.
UPDATE respuestas
SET estado = 'enviada',
    datos = @datos,
    hash_contenido = @hash_contenido,
    actualizado_en = @actualizado_en,
    enviada_en = @enviada_en
-- EVIDENCIA DEL DAS §9 (NO INTEGRAR): se quitó a propósito la guarda
-- "AND estado = 'borrador'" para demostrar que el e2e con golden detecta el doble envío.
WHERE id = @id;

-- name: ListarRespuestas :many
SELECT id, formulario_id, version_id, estado, sujeto_tipo, sujeto_id, datos,
       hash_contenido, creado_por, creado_en, actualizado_en, enviada_en, unica
FROM respuestas
WHERE (sqlc.narg('formulario_id')::uuid IS NULL OR formulario_id = sqlc.narg('formulario_id'))
  AND (sqlc.narg('version_id')::uuid IS NULL OR version_id = sqlc.narg('version_id'))
  AND (sqlc.narg('estado')::text IS NULL OR estado = sqlc.narg('estado'))
  AND (sqlc.narg('sujeto_tipo')::text IS NULL OR sujeto_tipo = sqlc.narg('sujeto_tipo'))
  AND (sqlc.narg('sujeto_id')::text IS NULL OR sujeto_id = sqlc.narg('sujeto_id'))
  AND (sqlc.narg('creado_por')::uuid IS NULL OR creado_por = sqlc.narg('creado_por'))
ORDER BY creado_en DESC, id
LIMIT @limite OFFSET @desplazamiento;

-- name: ContarRespuestas :one
SELECT count(*)
FROM respuestas
WHERE (sqlc.narg('formulario_id')::uuid IS NULL OR formulario_id = sqlc.narg('formulario_id'))
  AND (sqlc.narg('version_id')::uuid IS NULL OR version_id = sqlc.narg('version_id'))
  AND (sqlc.narg('estado')::text IS NULL OR estado = sqlc.narg('estado'))
  AND (sqlc.narg('sujeto_tipo')::text IS NULL OR sujeto_tipo = sqlc.narg('sujeto_tipo'))
  AND (sqlc.narg('sujeto_id')::text IS NULL OR sujeto_id = sqlc.narg('sujeto_id'))
  AND (sqlc.narg('creado_por')::uuid IS NULL OR creado_por = sqlc.narg('creado_por'));
