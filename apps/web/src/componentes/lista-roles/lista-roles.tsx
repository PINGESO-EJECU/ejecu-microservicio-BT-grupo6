import { Alerta, Insignia, Tarjeta } from "../../components/ui"
import { useListaRoles } from "./use-lista-roles"

export interface PropiedadesListaRoles {
  /** Origen de Identidad, sin `/api`. Vacío para el mismo origen; con el gateway, `"/identidad"`. */
  baseUrl: string
}

/** Roles del sistema y los permisos de cada uno. Requiere `roles:leer`. */
export function ListaRoles({ baseUrl }: Readonly<PropiedadesListaRoles>) {
  const { roles, cargando, error } = useListaRoles(baseUrl)

  let contenido
  if (cargando) {
    contenido = <Alerta variante="info">Cargando roles...</Alerta>
  } else if (error) {
    contenido = <Alerta variante="error">{error}</Alerta>
  } else {
    contenido = (
      <table className="ui-tabla">
        <thead>
          <tr>
            <th scope="col">Rol</th>
            <th scope="col">Descripción</th>
            <th scope="col">Permisos</th>
          </tr>
        </thead>
        <tbody>
          {roles.map((rol) => (
            <tr key={rol.id}>
              <th scope="row">{rol.nombre}</th>
              <td>{rol.descripcion}</td>
              <td>
                <div className="ui-fila">
                  {rol.permisos.length === 0 ? (
                    <span className="ui-texto-suave">Sin permisos</span>
                  ) : (
                    rol.permisos.map((permiso) => (
                      <Insignia key={permiso}>{permiso}</Insignia>
                    ))
                  )}
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    )
  }

  return (
    <div className="base-tecnica-ui">
      <Tarjeta titulo="Roles y permisos">{contenido}</Tarjeta>
    </div>
  )
}
