-- +goose Up
-- Claves Idempotency-Key de POST /api/usuarios. Cada fila se guarda en la misma transacción que
-- el alta, así que solo existe si la cuenta quedó creada. El alcance es quien hace la petición:
-- dos administradores pueden usar la misma clave sin chocar.
CREATE TABLE claves_idempotencia (
    actor_id uuid NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    operacion text NOT NULL,
    clave text NOT NULL CHECK (length(clave) BETWEEN 1 AND 255),
    -- SHA-256 de correo, nombre y rol normalizados. La clave de la cuenta no entra, ni siquiera
    -- como hash rápido.
    huella text NOT NULL,
    usuario_id uuid NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    creado_en timestamptz NOT NULL DEFAULT NOW(),
    expira_en timestamptz NOT NULL,
    PRIMARY KEY (actor_id, operacion, clave)
);

-- +goose Down
DROP TABLE IF EXISTS claves_idempotencia;
