-- Opciones de formulario que necesitan los productos que componen la base común:
--
-- * codigo: identificador estable y legible elegido por el producto (por ejemplo,
--   "consentimiento-practica"). Permite encontrar un formulario sin depender del nombre
--   y evita duplicados al volver a desplegar. Es opcional y único.
-- * respuesta_unica: si es true, cada usuario puede tener una sola respuesta (en
--   borrador o enviada) por sujeto. Si es false, se aceptan varias, por ejemplo para
--   llevar un historial de decisiones.
--
-- respuestas.unica copia la opción del formulario al iniciar la respuesta, para que un
-- índice único parcial la haga cumplir sin consultar otra tabla.

-- +goose Up
ALTER TABLE formularios
    ADD COLUMN codigo text
        CHECK (codigo ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(codigo) <= 80),
    ADD COLUMN respuesta_unica boolean NOT NULL DEFAULT false;

ALTER TABLE formularios
    ADD CONSTRAINT formularios_codigo_unico UNIQUE (codigo);

ALTER TABLE respuestas
    ADD COLUMN unica boolean NOT NULL DEFAULT false;

CREATE UNIQUE INDEX respuestas_unica_por_sujeto
    ON respuestas (formulario_id, creado_por, coalesce(sujeto_tipo, ''), coalesce(sujeto_id, ''))
    WHERE unica;

-- +goose Down
DROP INDEX respuestas_unica_por_sujeto;
ALTER TABLE respuestas DROP COLUMN unica;
ALTER TABLE formularios DROP CONSTRAINT formularios_codigo_unico;
ALTER TABLE formularios DROP COLUMN respuesta_unica, DROP COLUMN codigo;
