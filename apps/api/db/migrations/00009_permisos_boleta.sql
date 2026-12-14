-- +goose Up
INSERT INTO permisos (codigo, descripcion) VALUES
    ('boletas:consultar', 'Consultar las boletas emitidas y su detalle'),
    ('boletas:emitir', 'Emitir boletas'),
    ('boletas:anular', 'Anular boletas emitidas');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'boletas:consultar'),
    ('administrador', 'boletas:emitir'),
    ('administrador', 'boletas:anular'),
    ('operador', 'boletas:consultar'),
    ('operador', 'boletas:emitir'),
    ('auditor', 'boletas:consultar')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM permisos
WHERE codigo IN ('boletas:consultar', 'boletas:emitir', 'boletas:anular');