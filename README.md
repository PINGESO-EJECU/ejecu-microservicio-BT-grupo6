# Base Técnica · Grupo 6

Microservicio central de identidad, autenticación (JWT `EdDSA` + JWKS), roles y permisos para los servicios de Ejecución, construido desde las reglas del DAS.

## Requisitos

Go 1.26.12, Node 22.22.0, pnpm 10.13.1, Docker iniciado y Gitleaks 8.30.1. Las versiones se fijan exactamente; los parches de seguridad respecto al DAS original quedan registrados en los commits de actualización de dependencias.

## Preparación

    pnpm install --frozen-lockfile
    pnpm exec lefthook install
    cd apps/api && go mod download && cd ../..

Copiar `.env.example` a `.env` y reemplazar usuario, contraseña, base y URLs. Los valores de `DATABASE_URL` deben coincidir con `POSTGRES_USER`, `POSTGRES_PASSWORD` y `POSTGRES_DB`. No subir `.env` al repositorio.

    COMPOSE_PROFILES=dev docker compose up -d --build

- **Web:** http://127.0.0.1:5160
- **API:** http://127.0.0.1:5161
- **Documentación OpenAPI (`dev`):** http://127.0.0.1:5161/api/docs
- **Claves públicas JWKS:** http://127.0.0.1:5161/.well-known/jwks.json
- **Mailpit (`dev`):** http://127.0.0.1:8025

Con el perfil `dev`, el servicio `seed` se ejecuta después de `migrate` y carga cuatro cuentas ficticias, una por rol (`admin@`, `operador@`, `auditor@` e `invitado@base-tecnica.test`). Las claves se guardan solo como hash bcrypt y el seed es repetible: `ON CONFLICT DO NOTHING` no duplica cuentas ni reemplaza hashes existentes. La clave de demostración no se versiona; se entrega al equipo por un canal privado.

## Validación

    pnpm verify
    pnpm codegen
    pnpm test:e2e:api

El E2E levanta un contenedor PostgreSQL real mediante Testcontainers (o `TEST_DATABASE_URL`), inicia el binario real compilado con `-cover` y compara el reporte determinista contra `apps/api/e2e/testdata/salud.golden.md`. La cobertura de Go se exporta a `coverage.out` y la del frontend se obtiene desde Vitest (`apps/web/coverage/lcov.info`).

`pnpm codegen` genera `contracts/openapi.yaml` y `apps/web/src/tipos-api.d.ts`; ambos archivos se commitean. El contrato tiene su propia versión semántica (`VersionContrato` en `apps/api/internal/api/contrato.go`, que sale en `info.version`): mayor para cambios incompatibles, menor para operaciones, campos o claims nuevos y parche para descripciones. La CI falla si el contrato cambia respecto de `main` sin subirla. El backend sigue la arquitectura estricta `Handler → Service → Store` y repositorios SQL generados por `sqlc` en `apps/api/internal/repository/`. Las sesiones y la gestión de usuarios (`/api/usuarios`, `/api/roles`) trabajan contra PostgreSQL; cada operación de usuarios declara en el contrato el permiso que exige y deja su registro en la tabla `auditoria`, igual que cada inicio de sesión (exitoso o rechazado, sin guardar el correo escrito ni la clave) y cada cierre. `POST /api/usuarios` acepta `Idempotency-Key`: un reintento con la misma clave y los mismos datos, dentro de 24 horas, devuelve la cuenta ya creada (`Idempotent-Replayed: true`) y con otros datos responde `422`. Los endpoints `/healthz` y `/readyz` exponen el estado del proceso y la conectividad con PostgreSQL sin requerir autenticación. Cada petición deja un log JSON con `request_id`, `metodo`, `ruta`, `estado` y `duracion_ms`; el id llega o se devuelve en la cabecera `X-Request-Id`.

La guía para mostrar el Hito 2 (CRUD contra PostgreSQL, casos de fallo, logs y auditoría) está en [`docs/demo-hito-2.md`](docs/demo-hito-2.md).

## Autenticación, JWKS y Contratos Externos

- **Emisión y firma:** Este servicio actúa como proveedor de identidad y emite tokens JWT firmados con `EdDSA` (`Ed25519`) en la cookie `sesion` (`HttpOnly`, `Secure`, `SameSite=Lax`).
- **Distribución de claves:** Los microservicios consumidores validan los tokens apuntando su variable `AUTH_JWKS_URL` a `GET /.well-known/jwks.json`. El detalle del esquema de _claims_ y reglas de validación está documentado en `docs/contrato-jwt-jwks.md`.
- **Contratos externos:** Los contratos OpenAPI publicados por los demás grupos de Ejecución se almacenarán sin modificar en `contracts/externos/<servicio>.yaml` para generar sus clientes tipados con `oapi-codegen` y `openapi-typescript`.
- **Registro de servicios:** El contrato, la audiencia, los permisos y el estado de la integración de cada grupo están en [`docs/registro-servicios.md`](docs/registro-servicios.md).

## Microcomponentes (`@pingeso-ejecu/base-tecnica-ui`)

`apps/web` se publica como paquete npm en GitHub Packages con cuatro microcomponentes React (DAS, sección 3). Cada uno vive en `apps/web/src/componentes/<nombre>/` con su vista, su `.api.ts` (único lugar con `fetch`) y su `use-<nombre>.ts`, y no depende de rutas, layout ni estado global.

| Componente        | Props                                            | Permiso que usa                                                                                           |
| ----------------- | ------------------------------------------------ | --------------------------------------------------------------------------------------------------------- |
| `InicioSesion`    | `baseUrl`, `alIniciarSesion?(sesion)`            | Ninguno                                                                                                   |
| `SesionActual`    | `baseUrl`, `mostrarPermisos?`, `alCerrarSesion?` | Ninguno                                                                                                   |
| `GestionUsuarios` | `baseUrl`, `permisos`                            | `usuarios:leer`; `usuarios:crear` y `usuarios:editar` muestran sus acciones; `roles:leer` para elegir rol |
| `ListaRoles`      | `baseUrl`                                        | `roles:leer`                                                                                              |

`baseUrl` es el origen de Identidad sin `/api`: vacío si la app se sirve junto a Identidad, o el prefijo del gateway (`"/identidad"`). La sesión viaja en la cookie `sesion`; el token nunca pasa por JavaScript. `permisos` solo decide qué botones se muestran: Identidad vuelve a revisar cada permiso.

Instalación en la app que compone (token personal con `read:packages`, fuera del repo):

    # .npmrc del proyecto
    @pingeso-ejecu:registry=https://npm.pkg.github.com
    # ~/.npmrc
    //npm.pkg.github.com/:_authToken=<token>

    pnpm add @pingeso-ejecu/base-tecnica-ui

```tsx
import "@pingeso-ejecu/base-tecnica-ui/estilos.css"
import { GestionUsuarios, InicioSesion, SesionActual, type Sesion } from "@pingeso-ejecu/base-tecnica-ui"

<InicioSesion baseUrl="/identidad" alIniciarSesion={(sesion: Sesion) => guardar(sesion)} />
<SesionActual key={sesion.id} baseUrl="/identidad" alCerrarSesion={() => guardar(null)} />
<GestionUsuarios baseUrl="/identidad" permisos={sesion.permisos} />
```

- **Estilos:** todo queda bajo la clase `.base-tecnica-ui`, así no choca con los de la app. Las variables (`--color-primario`, etc.) se pueden sobrescribir en esa clase.
- **Tipos:** incluidos en el paquete; requieren `"moduleResolution": "bundler"` (el `tsconfig` del DAS).
- **Contrato:** cada versión trae el `openapi.yaml` que consume y lo declara en `contratoApi` de su `package.json` (versión del contrato, release `sha-<commit>` y commit).
- **Versiones:** el job `publicar` publica la `version` de `apps/web/package.json` si todavía no existe. Para publicar cambios se sube esa versión en el mismo PR (semver: mayor si cambian las props).
- **Desarrollo:** `pnpm --filter ./apps/web dev` monta los microcomponentes con mocks MSW (`operador@base-tecnica.test` / `demo`, solo del mock). `pnpm --filter ./apps/web build:paquete` deja el paquete en `apps/web/paquete/`.

## Gateway para la app compuesta

El `spa-server` de `apps/web` es la plantilla del DAS para la app que compone los microcomponentes. Además de reenviar `/api` a `BACKEND_URL`, reenvía `/<prefijo>/api/...` a cada servicio declarado en `SERVICIOS` (`prefijo=url` separados por comas), quitando el prefijo:

    SERVICIOS=catalogo=http://catalogo:8080,productos=http://productos:8080
    GET /catalogo/api/categorias  → http://catalogo:8080/api/categorias
    GET /productos/api/categorias → http://productos:8080/api/categorias

- **Un solo origen:** la cookie `sesion` llega a todos los servicios sin CORS. Por ser `Secure`, la app debe abrirse en `localhost`/`127.0.0.1` o por HTTPS.
- **Prefijo por servicio:** varios servicios publican las mismas rutas (`/api/categorias`, `/api/v1`); el prefijo los separa sin cambiar sus contratos. Cada microcomponente recibe su URL base por props (por ejemplo `"/catalogo"`).
- **Correlación:** asigna `X-Request-Id` si no viene o no es válido, lo envía al servicio y lo devuelve al navegador. Registra cada petición reenviada (destino, método, ruta, estado y duración) sin consulta, cabeceras ni cuerpo.
- **Fallas:** si el servicio no responde en 5 s, devuelve `502` `application/problem+json` con el nombre del servicio.
- Solo `/<prefijo>/api/` se reenvía; `/<prefijo>` y el resto de las rutas siguen siendo de la web (router de React).

## GitHub y SonarQube

Evidencia de CI y seguridad:

- [Ejecuciones del pipeline](https://github.com/PINGESO-EJECU/ejecu-microservicio-BT-grupo6/actions/workflows/ci.yaml)
- [Hallazgos de Code Scanning (Trivy, SARIF)](https://github.com/PINGESO-EJECU/ejecu-microservicio-BT-grupo6/security/code-scanning)
- [Registro de correcciones de dependencias](docs/actualizaciones-dependencias.md)
- SonarQube: el análisis y el Quality Gate se ejecutan en el job `calidad`; cuando la instancia remota no está disponible, se respalda con un análisis local de la versión demostrada.

La CI ejecuta los jobs obligatorios `calidad`, `seguridad` e `imagen` en cada Pull Request y push a `main`. No se omite SonarQube: el gate de calidad exige cobertura sobre código nuevo (≥ 60%), cero bugs/vulnerabilidades nuevas y revisión de _security hotspots_.

La rama `main` está protegida exigiendo Pull Request, al menos una aprobación de otro integrante del grupo y los tres checks requeridos en verde antes del merge.

## Publicación

Cada push a `main` que pasa `calidad`, `seguridad` e `imagen` ejecuta el job `publicar`:

- Sube a GHCR las mismas imágenes que escaneó el job `imagen`, sin reconstruirlas:
  `ghcr.io/pingeso-ejecu/base-tecnica-migrate:<sha>` y `ghcr.io/pingeso-ejecu/base-tecnica-api:<sha>`,
  con el SHA corto del commit. Arrancan en ese orden: `migrate` y después `api`.
- Las firma con Cosign sin llave (identidad OIDC del workflow) y les adjunta el SBOM CycloneDX
  generado con Trivy como atestación.
- Crea la release `sha-<sha>` con `openapi.yaml`, los dos SBOM y las notas de cambios.

Para verificar una imagen antes de usarla (el comando exacto, con el digest, está en cada release):

```bash
cosign verify ghcr.io/pingeso-ejecu/base-tecnica-api@sha256:<digest> \
  --certificate-identity https://github.com/PINGESO-EJECU/ejecu-microservicio-BT-grupo6/.github/workflows/ci.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Estado de Hitos

- **Completado (Hito 0 y avances Hito 1):**
  - Estructura base, Dockerfiles multi-stage `nonroot` fijados por digest y pipeline CI (`calidad`, `seguridad`, `imagen`).
  - Migraciones de esquema (`roles`, `permisos`, `roles_permisos`, `usuarios`, `auditoria`) y `seed` idempotente bajo perfil `dev` (`apps/api/db/seed/dev.sql`).
  - Catálogo de roles y permisos base, firma JWT `EdDSA` (`golang-jwt/jwt/v5`) y endpoint público `GET /.well-known/jwks.json`.
- **Pendiente (cierre Hito 1 y Hito 2):**
  - Middleware de logs estructurados JSON (`slog`) por petición y propagación de `X-Request-Id`.
  - Incorporar contratos externos de los demás grupos de Ejecución en `contracts/externos/` y registrar sus permisos.
  - Reemplazar mocks por persistencia real en PostgreSQL (`sqlc`), hash de contraseñas (`golang.org/x/crypto`) y auditoría de cambios.
  - Matriz de autorización probada por rol en `acceso_test.go`.

## Referencias

- **Lineamientos del curso:** DAS — Desarrollo de Microservicios.
- **Análisis de resiliencia:** `docs/modos-de-falla.md`.
