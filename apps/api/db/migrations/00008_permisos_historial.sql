-- +goose Up
INSERT INTO permisos (codigo, descripcion) VALUES
    ('historial:consultar', 'Consultar el historial de ventas y sus resúmenes'),
    ('inventario:consultar', 'Consultar el inventario y los cortes de inventario'),
    ('inventario:operar', 'Guardar cortes de inventario'),
    ('reportes:operar', 'Generar y descargar reportes');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'historial:consultar'),
    ('administrador', 'inventario:consultar'),
    ('administrador', 'inventario:operar'),
    ('administrador', 'reportes:operar'),
    ('operador', 'historial:consultar'),
    ('operador', 'inventario:consultar'),
    ('operador', 'inventario:operar'),
    ('operador', 'reportes:operar'),
    ('auditor', 'historial:consultar'),
    ('auditor', 'inventario:consultar')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM permisos
WHERE codigo IN (
    'historial:consultar', 'inventario:consultar', 'inventario:operar', 'reportes:operar'
);