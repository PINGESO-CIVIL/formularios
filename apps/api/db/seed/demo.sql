-- Carga opcional del perfil dev: un formulario publicado con una respuesta enviada.
-- Los UUID fijos y ON CONFLICT DO NOTHING permiten repetirla sin duplicar el ejemplo.
WITH formulario_demo AS (
    INSERT INTO formularios (id, nombre, descripcion, categoria, creado_por)
    VALUES (
        'd3400000-0000-4000-8000-000000000001',
        'Encuesta de satisfacción de ejemplo',
        'Formulario de demostración para el entorno de desarrollo.',
        'demo',
        'd3400000-0000-4000-8000-000000000003'
    )
    ON CONFLICT (id) DO NOTHING
    RETURNING id, creado_por
)
INSERT INTO versiones_formulario (
    id, formulario_id, numero, estado, esquema, creado_por, publicada_por, publicada_en
)
SELECT
    'd3400000-0000-4000-8000-000000000002',
    id,
    1,
    'publicada',
    '{
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "properties": {
        "calificacion": {"title": "Calificación", "type": "integer", "minimum": 1, "maximum": 5},
        "comentario": {"title": "Comentario", "type": "string", "maxLength": 500}
      },
      "required": ["calificacion"]
    }'::jsonb,
    creado_por,
    creado_por,
    now()
FROM formulario_demo;

-- Respuesta enviada de ejemplo sobre la versión publicada. hash_contenido es el sha256 del
-- JSON de datos tal como lo calcula la API al enviar (claves ordenadas, sin espacios).
INSERT INTO respuestas (
    id, formulario_id, version_id, estado, sujeto_tipo, sujeto_id, datos, hash_contenido,
    creado_por, creado_en, actualizado_en, enviada_en
)
VALUES (
    'd3400000-0000-4000-8000-000000000004',
    'd3400000-0000-4000-8000-000000000001',
    'd3400000-0000-4000-8000-000000000002',
    'enviada',
    'atencion',
    'demo-001',
    '{"calificacion": 5, "comentario": "Atención rápida y amable."}'::jsonb,
    'sha256:f9c7c7c237873c4a58816853edd89a81b8b856e8b698e25998f0ca19155cc0be',
    'd3400000-0000-4000-8000-000000000005',
    now(),
    now(),
    now()
)
ON CONFLICT (id) DO NOTHING;
