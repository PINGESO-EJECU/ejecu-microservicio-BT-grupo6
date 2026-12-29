# Registro de servicios de Ejecución

Este documento reúne, en un solo lugar, cómo se integra cada paquete de Ejecución con Identidad (Grupo 6). Indica dónde está su contrato, qué audiencia y qué permisos usa, y en qué estado está su integración. Responde a la parte de «contratos e integración entre paquetes» que Ideas asigna a la Base técnica y a las reglas de contratos del DAS (§2).

**Corte:** 27 de diciembre de 2026. Los datos salen de la rama `main` de cada repositorio de [PINGESO-EJECU](https://github.com/PINGESO-EJECU) y de las pruebas informadas por cada grupo.

## Resumen

| Grupo | Servicio                                                                                                        | Contrato (versión)                                                                                                                               | Audiencia (`aud`) | Permisos                                                                                              | Integración con Identidad                                 |
| :---- | :-------------------------------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------------------------------------- | :---------------- | :---------------------------------------------------------------------------------------------------- | :-------------------------------------------------------- |
| G1    | [Boleta y anulación](https://github.com/PINGESO-EJECU/boleta)                                                   | [`openapi.yaml`](https://github.com/PINGESO-EJECU/boleta/blob/main/contracts/openapi.yaml) (1.0.0)                                               | No exige          | `boletas:consultar`, `boletas:emitir`, `boletas:anular`                                               | Permisos creados (migración 00009); pruebas por confirmar |
| G2    | [Catálogo](https://github.com/PINGESO-EJECU/ejecu-catalogo-grupo2)                                              | [`openapi.yaml`](https://github.com/PINGESO-EJECU/ejecu-catalogo-grupo2/blob/main/contracts/openapi.yaml) (0.1.0)                                | `catalogo`        | `catalogo:operar`, `catalogo:administrar`                                                             | Validada el 12-12                                         |
| G3    | [Productos](https://github.com/PINGESO-EJECU/ejecu-productos)                                                   | [`openapi.yaml`](https://github.com/PINGESO-EJECU/ejecu-productos/blob/main/contracts/openapi.yaml) (dev)                                        | `productos`       | `productos:administrar`                                                                               | Permisos creados (migración 00011); pruebas por confirmar |
| G4    | [Historial e inventario](https://github.com/PINGESO-EJECU/Pingeso-Historial-e-inventario-Grupo-de-desarrollo-4) | [`openapi.yaml`](https://github.com/PINGESO-EJECU/Pingeso-Historial-e-inventario-Grupo-de-desarrollo-4/blob/main/contracts/openapi.yaml) (0.2.0) | No exige          | `historial:consultar`, `inventario:consultar`, `inventario:operar`, `reportes:operar`                 | Permisos creados (migración 00008); pruebas por confirmar |
| G5    | [Ranking y rentabilidad](https://github.com/PINGESO-EJECU/ejecu-ranking-grupo5)                                 | [`openapi.yaml`](https://github.com/PINGESO-EJECU/ejecu-ranking-grupo5/blob/main/contracts/openapi.yaml) (0.0.0)                                 | No exige          | No define. Consulta Ventas con el JWT del usuario, que necesita `ventas:consultar`                    | Configuración enviada el 13-12; pruebas por confirmar     |
| G6    | Identidad (este repositorio)                                                                                    | [`openapi.yaml`](../contracts/openapi.yaml) (1.2.0)                                                                                              | Emisor            | `usuarios:leer`, `usuarios:crear`, `usuarios:editar`, `roles:leer`, `sesiones:leer`, `auditoria:leer` | Proveedor                                                 |
| G7    | [IVA y exportación](https://github.com/PINGESO-EJECU/servicio-iva)                                              | [`openapi.yaml`](https://github.com/PINGESO-EJECU/servicio-iva/blob/main/contracts/openapi.yaml)                                                 | `iva`             | `iva:consultar`, `iva:exportar`, `iva:operar`                                                         | Permisos creados (migración 00012); pruebas por confirmar |
| G8    | [Stock](https://github.com/PINGESO-EJECU/stock_pingeso)                                                         | [`openapi.yaml`](https://github.com/PINGESO-EJECU/stock_pingeso/blob/main/contracts/openapi.yaml) (1.0.0)                                        | `stock`           | `stock:consultar`, `stock:operar`, `stock:administrar`                                                | Validada el 12-12                                         |
| G9    | [Registro de ventas](https://github.com/PINGESO-EJECU/ejecu-registro-ventas)                                    | [`openapi.yaml`](https://github.com/PINGESO-EJECU/ejecu-registro-ventas/blob/main/contracts/openapi.yaml) (1.0.0)                                | `registro-ventas` | `ventas:consultar`, `ventas:operar`                                                                   | Configuración enviada el 13-12; pruebas por confirmar     |

Todos los servicios validan el JWT con `AUTH_JWKS_URL` apuntando a `GET /.well-known/jwks.json` de Identidad y `AUTH_ISSUER=base-tecnica-grupo6`, según [`contrato-jwt-jwks.md`](contrato-jwt-jwks.md). Las cuentas de prueba de cada grupo se entregan por mensaje privado y nunca se publican en un repositorio.

## Detalle de la integración

- **Catálogo (G2):** el 12-12 validó con un JWT real de Identidad la firma, `iss`, `aud`, los permisos por operación y la auditoría con el `sub`.
- **Stock (G8):** el 12-12 validó sin token (`401`), administrador (`200`), auditor (`200` al consultar y `403` al operar) y operador (`201` en una entrada y `403` en un ajuste).
- **Registro de ventas (G9):** exige `iss`, `aud` y un `sub` con formato UUID, y revisa el permiso de cada operación. Al registrar una venta reenvía el JWT a Stock.
- **Ranking (G5):** valida la firma y `exp`, sin audiencia ni permisos propios. Reenvía el JWT a Registro de ventas, que sí revisa `ventas:consultar`.
- **Boleta (G1):** declara sus permisos en el código, pero con `AUTH_JWKS_URL` vacío no bloquea. Identidad ya los tiene (migración `00009`): `administrador` recibe los tres, `operador` consultar y emitir, y `auditor` consultar.
- **Historial e inventario (G4):** usa los roles contador, bodeguero y vendedor, que no existen en Identidad. Sus permisos ya existen (migración `00008`): `administrador` y `operador` reciben los cuatro, y `auditor` solo los de consulta (`historial:consultar` e `inventario:consultar`). Falta que G4 confirme qué cuentas usa en cada rol.
- **Productos (G3):** valida el JWT con `AUTH_AUDIENCE=productos` y exige `productos:administrar` en `POST`, `PATCH` y `DELETE /api/productos` y en `POST` y `DELETE /api/productos/{id}/imagen`; los `GET` son públicos. El permiso existe desde la migración `00011` y solo lo recibe `administrador`.
- **IVA y exportación (G7):** valida el JWT con `AUTH_AUDIENCE=iva` y revisa `iva:consultar` (periodos e IVA de cada venta), `iva:operar` (registrar y anular el IVA de una venta) e `iva:exportar` (exportar los periodos). Identidad aplica la matriz que propone el servicio (migración `00012`): `administrador` recibe los tres, `operador` consultar y operar, y `auditor` consultar y exportar.

## Dependencias entre servicios

Cada consumidor guarda una copia del contrato de su proveedor en `contracts/externos/` (DAS §2).

| Consumidor              | Consume                              |
| :---------------------- | :----------------------------------- |
| Boleta (G1)             | Stock, Registro de ventas            |
| Catálogo (G2)           | Productos, Stock                     |
| Historial (G4)          | Identidad, Stock, Registro de ventas |
| Ranking (G5)            | Productos, Registro de ventas        |
| IVA y exportación (G7)  | Registro de ventas, según Ideas      |
| Stock (G8)              | Productos                            |
| Registro de ventas (G9) | Productos, Stock                     |

Cuando un servicio reenvía el JWT del usuario a otro, el token debe incluir las audiencias de ambos. Hoy los servicios que exigen `aud` son Catálogo, Stock, Registro de ventas, Productos e IVA, y los cinco están en `JWT_AUDIENCES=catalogo,stock,registro-ventas,productos,iva`. Si otro servicio empieza a exigir audiencia, se agrega su identificador a esa lista.

## Observaciones abiertas

- **Claim `nombre` (resuelto en el contrato 1.0.0).** Identidad emite `nombre` en el JWT y en la sesión, como lo lee Historial (G4) para su auditoría. Los tokens emitidos antes de ese cambio no lo traen hasta volver a iniciar sesión.

- **La copia del contrato de Identidad en Historial es temporal.** Su `contracts/externos/identidad.yaml` solo describe el JWKS y no coincide con [`contracts/openapi.yaml`](../contracts/openapi.yaml). Conviene que copien el contrato publicado en el release de este repositorio, que desde 1.0.0 declara su versión en `info.version`.
- **El `.env.example` de Stock** aún tiene valores de ejemplo (`replace-with-...`) en `AUTH_ISSUER` y `AUTH_AUDIENCE`. Los valores reales son `base-tecnica-grupo6` y `stock`.

## Cómo actualizar este registro

1. Al agregar permisos o audiencias de un grupo, actualizar su fila en el mismo PR que trae la migración o el cambio de `JWT_AUDIENCES`.
2. Cuando un grupo confirme sus pruebas contra Identidad, cambiar su estado a «Validada» con la fecha.
3. Si un grupo cambia de contrato o de versión, actualizar el enlace y la versión.
