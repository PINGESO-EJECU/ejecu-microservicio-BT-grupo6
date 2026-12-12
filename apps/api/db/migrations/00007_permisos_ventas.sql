-- +goose Up
INSERT INTO permisos (codigo, descripcion) VALUES
    ('ventas:consultar', 'Consultar las ventas registradas y su detalle'),
    ('ventas:operar', 'Registrar, editar y eliminar ventas');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'ventas:consultar'),
    ('administrador', 'ventas:operar'),
    ('operador', 'ventas:consultar'),
    ('operador', 'ventas:operar'),
    ('auditor', 'ventas:consultar')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM permisos
WHERE codigo IN ('ventas:consultar', 'ventas:operar');
