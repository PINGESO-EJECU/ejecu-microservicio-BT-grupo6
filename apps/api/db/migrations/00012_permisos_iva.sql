-- +goose Up
-- Matriz propuesta por el servicio de IVA (PermisosPorRol en servicio-iva/apps/api/internal/auth).
INSERT INTO permisos (codigo, descripcion) VALUES
    ('iva:consultar', 'Consultar los periodos de IVA y el IVA de cada venta'),
    ('iva:exportar', 'Exportar los periodos de IVA'),
    ('iva:operar', 'Registrar y anular el IVA de las ventas');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'iva:consultar'),
    ('administrador', 'iva:exportar'),
    ('administrador', 'iva:operar'),
    ('operador', 'iva:consultar'),
    ('operador', 'iva:operar'),
    ('auditor', 'iva:consultar'),
    ('auditor', 'iva:exportar')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM permisos
WHERE codigo IN ('iva:consultar', 'iva:exportar', 'iva:operar');
