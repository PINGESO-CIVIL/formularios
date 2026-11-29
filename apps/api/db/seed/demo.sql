-- Carga opcional del perfil dev. El UUID fijo evita duplicar el ejemplo al repetirla.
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
