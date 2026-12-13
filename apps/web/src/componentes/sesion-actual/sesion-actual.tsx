import { Alerta, Boton, Insignia } from "../../components/ui"
import { useSesionActual } from "./use-sesion-actual"

export interface PropiedadesSesionActual {
  /** Origen de Identidad, sin `/api`. Vacío para el mismo origen; con el gateway, `"/identidad"`. */
  baseUrl: string
  /** Muestra los permisos del token además del rol. */
  mostrarPermisos?: boolean
  /** Se llama después de cerrar la sesión. */
  alCerrarSesion?: () => void
}

/**
 * Usuario conectado, su rol y el botón para cerrar sesión. Consulta la sesión al montarse:
 * para refrescarla después de un login, la app puede volver a montarlo con otra `key`.
 */
export function SesionActual({
  baseUrl,
  mostrarPermisos = false,
  alCerrarSesion,
}: Readonly<PropiedadesSesionActual>) {
  const { sesion, cargando, error, cerrar } = useSesionActual(baseUrl, alCerrarSesion)

  let contenido
  if (cargando) {
    contenido = <span className="ui-texto-suave">Verificando sesión...</span>
  } else if (error) {
    contenido = <Alerta variante="error">{error}</Alerta>
  } else if (!sesion) {
    contenido = <span className="ui-texto-suave">No hay una sesión activa.</span>
  } else {
    contenido = (
      <>
        {/* Los tokens emitidos antes del claim `nombre` lo traen vacío: se muestra el correo. */}
        <strong title={sesion.correo}>{sesion.nombre || sesion.correo}</strong>
        <Insignia>{sesion.rol}</Insignia>
        <Boton variante="secundario" type="button" onClick={() => void cerrar()}>
          Cerrar sesión
        </Boton>
        {mostrarPermisos && (
          <ul
            aria-label="Permisos"
            className="ui-fila"
            style={{ listStyle: "none", margin: 0, padding: 0 }}
          >
            {sesion.permisos.map((permiso) => (
              <li key={permiso}>
                <Insignia>{permiso}</Insignia>
              </li>
            ))}
          </ul>
        )}
      </>
    )
  }

  return (
    <div className="base-tecnica-ui ui-fila" role="group" aria-label="Sesión actual">
      {contenido}
    </div>
  )
}
