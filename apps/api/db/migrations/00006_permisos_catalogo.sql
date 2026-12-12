-- +goose Up
INSERT INTO permisos (codigo, descripcion) VALUES
    ('catalogo:operar', 'Consultar el catálogo y sus categorías'),
    ('catalogo:administrar', 'Publicar, editar y quitar productos del catálogo');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'catalogo:operar'),
    ('administrador', 'catalogo:administrar'),
    ('operador', 'catalogo:operar')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM permisos
WHERE codigo IN ('catalogo:operar', 'catalogo:administrar');
