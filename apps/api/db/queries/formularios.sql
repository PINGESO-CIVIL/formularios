-- Formularios y versiones (RF-FOR-01 a 06). Las reglas de negocio viven en el service;
-- estas consultas solo agregan las guardas que deben ser atómicas en la base
-- (WHERE estado = ..., FOR UPDATE), respaldadas por los índices únicos de las migraciones.

-- name: CrearFormulario :exec
INSERT INTO formularios (
    id, codigo, nombre, descripcion, categoria, etiquetas, estado, respuesta_unica,
    creado_por, creado_en, actualizado_en
) VALUES (
    @id, sqlc.narg('codigo'), @nombre, @descripcion, @categoria, @etiquetas, @estado,
    @respuesta_unica, @creado_por, @creado_en, @actualizado_en
);

-- name: ObtenerFormulario :one
SELECT f.id, f.codigo, f.nombre, f.descripcion, f.categoria, f.etiquetas, f.estado,
       f.respuesta_unica, f.creado_por, f.creado_en, f.actualizado_en
FROM formularios f
WHERE f.id = @id;

-- name: VersionesVigentes :many
-- Última versión publicada de cada formulario pedido (version_vigente del contrato).
SELECT DISTINCT ON (formulario_id) formulario_id, id, numero, publicada_en
FROM versiones_formulario
WHERE formulario_id = ANY(@formulario_ids::uuid[]) AND estado = 'publicada'
ORDER BY formulario_id, numero DESC;

-- name: BloquearFormulario :one
-- Toma el candado de fila del formulario para serializar la creación de versiones
-- (RN-FOR-03) y leer su estado sin carreras.
SELECT estado FROM formularios WHERE id = @id FOR UPDATE;

-- name: ActualizarFormularioActivo :execrows
-- Solo un formulario activo se modifica o se archiva; 0 filas significa que no existe o
-- que ya estaba archivado.
UPDATE formularios
SET nombre = @nombre,
    descripcion = @descripcion,
    categoria = @categoria,
    etiquetas = @etiquetas,
    estado = @estado,
    respuesta_unica = @respuesta_unica,
    actualizado_en = @actualizado_en
WHERE id = @id AND estado = 'activo';

-- name: ListarFormularios :many
SELECT f.id, f.codigo, f.nombre, f.descripcion, f.categoria, f.etiquetas, f.estado,
       f.respuesta_unica, f.creado_por, f.creado_en, f.actualizado_en
FROM formularios f
WHERE (sqlc.narg('estado')::text IS NULL OR f.estado = sqlc.narg('estado'))
  AND (sqlc.narg('categoria')::text IS NULL OR f.categoria = sqlc.narg('categoria'))
  AND (sqlc.narg('codigo')::text IS NULL OR f.codigo = sqlc.narg('codigo'))
  AND (sqlc.narg('patron')::text IS NULL OR f.nombre ILIKE sqlc.narg('patron'))
ORDER BY f.creado_en DESC, f.id
LIMIT @limite OFFSET @desplazamiento;

-- name: ContarFormularios :one
SELECT count(*)
FROM formularios f
WHERE (sqlc.narg('estado')::text IS NULL OR f.estado = sqlc.narg('estado'))
  AND (sqlc.narg('categoria')::text IS NULL OR f.categoria = sqlc.narg('categoria'))
  AND (sqlc.narg('codigo')::text IS NULL OR f.codigo = sqlc.narg('codigo'))
  AND (sqlc.narg('patron')::text IS NULL OR f.nombre ILIKE sqlc.narg('patron'));

-- name: SiguienteNumeroVersion :one
SELECT (coalesce(max(numero), 0) + 1)::integer AS numero
FROM versiones_formulario
WHERE formulario_id = @formulario_id;

-- name: CrearVersion :exec
INSERT INTO versiones_formulario (
    id, formulario_id, numero, estado, esquema, esquema_ui, notas, creado_por, creado_en
) VALUES (
    @id, @formulario_id, @numero, 'borrador', @esquema, @esquema_ui, @notas, @creado_por,
    @creado_en
);

-- name: ObtenerVersion :one
SELECT id, formulario_id, numero, estado, esquema, esquema_ui, notas, creado_por, creado_en,
       publicada_por, publicada_en
FROM versiones_formulario
WHERE formulario_id = @formulario_id AND id = @id;

-- name: UltimaVersion :one
SELECT id, formulario_id, numero, estado, esquema, esquema_ui, notas, creado_por, creado_en,
       publicada_por, publicada_en
FROM versiones_formulario
WHERE formulario_id = @formulario_id
ORDER BY numero DESC
LIMIT 1;

-- name: ActualizarBorrador :execrows
-- Edita o publica un borrador. La guarda estado = 'borrador' hace inmutable a una versión
-- publicada aunque dos peticiones lleguen al mismo tiempo (RN-FOR-01).
UPDATE versiones_formulario
SET esquema = @esquema,
    esquema_ui = @esquema_ui,
    notas = @notas,
    estado = @estado,
    publicada_por = sqlc.narg('publicada_por'),
    publicada_en = sqlc.narg('publicada_en')
WHERE formulario_id = @formulario_id AND id = @id AND estado = 'borrador';

-- name: ListarVersiones :many
SELECT id, formulario_id, numero, estado, esquema, esquema_ui, notas, creado_por, creado_en,
       publicada_por, publicada_en
FROM versiones_formulario
WHERE formulario_id = @formulario_id
  AND (sqlc.narg('estado')::text IS NULL OR estado = sqlc.narg('estado'))
ORDER BY numero DESC
LIMIT @limite OFFSET @desplazamiento;

-- name: ContarVersiones :one
SELECT count(*)
FROM versiones_formulario
WHERE formulario_id = @formulario_id
  AND (sqlc.narg('estado')::text IS NULL OR estado = sqlc.narg('estado'));
