-- +goose Up
INSERT INTO permisos (codigo, descripcion) VALUES
    ('productos:administrar', 'Crear, editar y eliminar productos y sus imágenes');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'productos:administrar')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM permisos
WHERE codigo = 'productos:administrar';
