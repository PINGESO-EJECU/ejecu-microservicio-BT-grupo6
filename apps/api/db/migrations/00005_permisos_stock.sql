-- +goose Up
INSERT INTO permisos (codigo, descripcion) VALUES
    ('stock:consultar', 'Consultar existencias e historial de movimientos'),
    ('stock:operar', 'Registrar entradas y salidas de stock'),
    ('stock:administrar', 'Registrar ajustes de stock');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'stock:consultar'),
    ('administrador', 'stock:operar'),
    ('administrador', 'stock:administrar'),
    ('operador', 'stock:consultar'),
    ('operador', 'stock:operar'),
    ('auditor', 'stock:consultar')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM permisos
WHERE codigo IN ('stock:consultar', 'stock:operar', 'stock:administrar');
