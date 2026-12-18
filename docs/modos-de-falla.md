# Modos de falla

## Sesiones

| Falla                                             | Prevención                                                                                                                      | Verificación                                                                                   |
| ------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| Inicio con credenciales incorrectas               | Se responde `401`.                                                                                                              | El E2E envía una clave incorrecta.                                                             |
| Consulta sin sesión                               | Se responde `401` si falta la cookie o no coincide.                                                                             | El E2E consulta antes de iniciar sesión.                                                       |
| La cookie sigue activa al cerrar                  | La respuesta expira la cookie con el mismo nombre y ruta.                                                                       | El E2E consulta después del cierre y espera `401`.                                             |
| Las sesiones no responden en producción           | Las rutas se registran en todos los entornos.                                                                                   | La prueba de arranque en `prod` no espera `404`.                                               |
| Un inicio de sesión no queda registrado           | Cada intento escribe en `auditoria` antes de responder; si no puede, responde `500` y no entrega token.                         | El e2e lista la auditoría de sesiones; las pruebas del servicio simulan el fallo del registro. |
| El tiempo de respuesta revela qué correos existen | Los tres rechazos (correo desconocido, clave incorrecta y cuenta inactiva) hacen la misma escritura y responden el mismo `401`. | Las pruebas del servicio revisan un registro por rechazo, con su motivo.                       |
| La auditoría de sesiones guarda datos del intento | El rechazo guarda solo el motivo; el correo escrito y la clave nunca se guardan.                                                | El e2e falla si un detalle contiene `@`, la clave o un hash bcrypt.                            |
| Un cierre de sesión no queda registrado           | Si la cookie es válida se registra `sesiones.cerrar`; si el registro falla, igual se cierra y queda un log de error.            | El e2e cierra con sesión (un registro) y sin sesión (ninguno).                                 |

## Esquema de usuarios y roles

| Falla                                    | Prevención                                             | Verificación                                           |
| ---------------------------------------- | ------------------------------------------------------ | ------------------------------------------------------ |
| Dos usuarios con el mismo correo         | Índice único sobre `lower(correo)`.                    | Se insertan `Ana@x.cl` y `ana@x.cl`; la segunda falla. |
| Usuario sin rol o con un rol inexistente | `rol_id` es `NOT NULL` con clave foránea a `roles`.    | Se prueban ambos casos y los dos fallan.               |
| Borrar un rol que tiene usuarios         | `usuarios.rol_id` usa `ON DELETE RESTRICT`.            | Se borra un rol en uso y falla.                        |
| Rol o permiso duplicado                  | `roles.nombre` y `permisos.codigo` son `UNIQUE`.       | Se insertan duplicados y fallan.                       |
| Mismo permiso dos veces en un rol        | Clave primaria `(rol_id, permiso_id)`.                 | Se repite la pareja y falla.                           |
| Permisos huérfanos al borrar un rol      | `roles_permisos` usa `ON DELETE CASCADE`.              | Se borra un rol sin usuarios y no quedan filas.        |
| Clave guardada en texto plano            | Columna `clave_hash`; el servicio guarda solo el hash. | El e2e del alta comprueba que no se guarda la clave.   |
| Migración que no se puede revertir       | Cada migración tiene su sección `Down`.                | Se ejecuta `down` y luego `up` sin errores.            |

## Gestión de usuarios

| Falla                                              | Prevención                                                                                                                                                            | Verificación                                                                                 |
| -------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| Petición sin sesión o con un token alterado        | Cada operación verifica la firma del JWT antes de leer la entrada y responde `401`.                                                                                   | `acceso_test.go` prueba sin cookie y con la firma cambiada.                                  |
| Una cuenta usa una operación que su rol no permite | Cada operación declara su permiso en el contrato y se revisa contra PostgreSQL; si falta, `403`.                                                                      | `acceso_test.go` cruza los cuatro roles con los cinco endpoints.                             |
| Una cuenta desactivada sigue operando con su token | El permiso se revisa contra el estado actual de la cuenta, no contra el token: responde `401`.                                                                        | El e2e desactiva una cuenta con sesión iniciada y repite la petición.                        |
| Dos altas simultáneas con el mismo correo          | Índice único sobre `lower(correo)`; el error `23505` se traduce a `409`.                                                                                              | El e2e envía las dos altas a la vez y espera un `201`, un `409` y una fila.                  |
| Un reintento del alta crea una segunda cuenta      | Con `Idempotency-Key`, la clave se guarda en la misma transacción que la cuenta; un reintento con los mismos datos devuelve esa cuenta (`Idempotent-Replayed: true`). | El e2e reintenta con el correo en otro formato y cuenta una fila y un registro de auditoría. |
| Dos reintentos simultáneos con la misma clave      | Un `pg_advisory_xact_lock` por clave hace esperar al segundo, que luego encuentra la clave guardada.                                                                  | El e2e envía los dos a la vez y espera dos `201` con la misma cuenta.                        |
| Se reutiliza una clave con otros datos             | Se compara la huella (SHA-256 de correo, nombre y rol) y se responde `422` sin crear nada.                                                                            | El e2e cambia el nombre con la misma clave.                                                  |
| La tabla de claves guarda la clave de la cuenta    | La huella no incluye la clave, ni siquiera como hash rápido.                                                                                                          | Las pruebas del servicio cambian la clave y la huella no cambia.                             |
| Un cambio queda sin registro de auditoría          | El cambio y su registro de auditoría van en la misma transacción.                                                                                                     | El e2e lista la auditoría; los intentos rechazados no dejan registros.                       |
| La auditoría guarda la clave                       | El detalle solo lleva correo, rol, nombre o estado.                                                                                                                   | El e2e falla si el detalle contiene `clave` o un hash bcrypt.                                |
| Clave de más de 72 bytes que bcrypt truncaría      | El alta la rechaza con `422` antes de calcular el hash.                                                                                                               | El e2e intenta un alta con 73 bytes.                                                         |
| Desactivar una cuenta borra su nombre o su rol     | `PATCH` solo cambia los campos enviados (`COALESCE` en la consulta).                                                                                                  | El e2e desactiva y compara nombre y rol.                                                     |
| Quien administra se desactiva o se quita el rol    | Nadie puede desactivar su propia cuenta ni cambiar su propio rol (`422`); siempre queda quien hizo el cambio.                                                         | El e2e intenta ambas cosas con el administrador y luego lista usuarios.                      |

## Logs y correlación

| Falla                                                     | Prevención                                                                                      | Verificación                                                             |
| --------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| No se puede seguir una petición en los logs               | Cada petición recibe un `request_id` que se devuelve en `X-Request-Id` y va en todos sus logs.  | El e2e busca el log de acceso y el de error de un id conocido.           |
| Un cliente inyecta texto o infla los logs con la cabecera | Solo se acepta un `X-Request-Id` de 1 a 128 caracteres `[A-Za-z0-9._:-]`; si no, se genera uno. | El e2e envía un id con espacios y otro de 129 caracteres.                |
| Claves, tokens o cookies quedan en los logs               | El log de acceso no registra la consulta, las cabeceras, las cookies ni el cuerpo.              | El e2e busca en toda la salida las claves, el token, `$2a$` y `sesion=`. |
| Los ids de la URL multiplican las rutas distintas         | Se registra el patrón (`/api/usuarios/{id}`) en vez de la ruta concreta.                        | El e2e revisa que ninguna ruta de usuario registrada lleve el id.        |
| Un error 500 no se distingue entre los demás              | El log de acceso de un 5xx va con nivel `ERROR`.                                                | El e2e detiene PostgreSQL e inicia sesión con un id conocido.            |
