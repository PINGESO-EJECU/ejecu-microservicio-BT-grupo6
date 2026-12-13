import { useState, type SubmitEvent } from "react"
import {
  Alerta,
  Boton,
  CampoTexto,
  Insignia,
  Selector,
  Tarjeta,
} from "../../components/ui"
import { useGestionUsuarios } from "./use-gestion-usuarios"

export interface PropiedadesGestionUsuarios {
  /** Origen de Identidad, sin `/api`. Vacío para el mismo origen; con el gateway, `"/identidad"`. */
  baseUrl: string
  /**
   * Permisos de la sesión (por ejemplo, `sesion.permisos`). Solo deciden qué acciones se
   * muestran: Identidad vuelve a revisar cada permiso en el servidor.
   */
  permisos: readonly string[]
}

const formularioVacio = { nombre: "", correo: "", clave: "", rol: "" }

/** Lista de usuarios con alta, cambio de rol y activación. Requiere `usuarios:leer`. */
export function GestionUsuarios({
  baseUrl,
  permisos,
}: Readonly<PropiedadesGestionUsuarios>) {
  const { usuarios, roles, cargando, guardando, error, crear, actualizar } =
    useGestionUsuarios(baseUrl)
  const [formulario, setFormulario] = useState(formularioVacio)
  const puedeCrear = permisos.includes("usuarios:crear")
  const puedeEditar = permisos.includes("usuarios:editar")

  async function enviar(evento: SubmitEvent<HTMLFormElement>) {
    evento.preventDefault()
    const rol = formulario.rol || roles[0]
    if (rol && (await crear({ ...formulario, rol }))) {
      setFormulario(formularioVacio)
    }
  }

  return (
    <div className="base-tecnica-ui" style={{ display: "grid", gap: "1rem" }}>
      <Tarjeta titulo="Usuarios">
        {error && (
          <div style={{ marginBottom: "1rem" }}>
            <Alerta variante="error">{error}</Alerta>
          </div>
        )}
        {cargando ? (
          <Alerta variante="info">Cargando usuarios...</Alerta>
        ) : (
          <table className="ui-tabla">
            <thead>
              <tr>
                <th scope="col">Nombre</th>
                <th scope="col">Correo</th>
                <th scope="col">Rol</th>
                <th scope="col">Estado</th>
              </tr>
            </thead>
            <tbody>
              {usuarios.map((usuario) => (
                <tr key={usuario.id}>
                  <th scope="row">{usuario.nombre}</th>
                  <td>{usuario.correo}</td>
                  <td>
                    {puedeEditar && roles.length > 0 ? (
                      <select
                        className="ui-input"
                        aria-label={`Rol de ${usuario.correo}`}
                        value={usuario.rol}
                        disabled={guardando}
                        onChange={(e) =>
                          void actualizar(usuario.id, { rol: e.target.value })
                        }
                      >
                        {roles.map((rol) => (
                          <option key={rol} value={rol}>
                            {rol}
                          </option>
                        ))}
                      </select>
                    ) : (
                      <Insignia>{usuario.rol}</Insignia>
                    )}
                  </td>
                  <td>
                    <div className="ui-fila">
                      <span>{usuario.activo ? "Activo" : "Inactivo"}</span>
                      {puedeEditar && (
                        <Boton
                          variante="secundario"
                          type="button"
                          disabled={guardando}
                          aria-label={`${usuario.activo ? "Desactivar" : "Activar"} ${usuario.correo}`}
                          onClick={() =>
                            void actualizar(usuario.id, { activo: !usuario.activo })
                          }
                        >
                          {usuario.activo ? "Desactivar" : "Activar"}
                        </Boton>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Tarjeta>

      {puedeCrear && !cargando && (
        <Tarjeta titulo="Nuevo usuario">
          <form
            onSubmit={enviar}
            style={{ display: "grid", gap: "0.75rem", maxWidth: "420px" }}
          >
            <CampoTexto
              etiqueta="Nombre"
              required
              maxLength={120}
              value={formulario.nombre}
              onChange={(e) => setFormulario({ ...formulario, nombre: e.target.value })}
            />
            <CampoTexto
              etiqueta="Correo"
              type="email"
              required
              maxLength={254}
              value={formulario.correo}
              onChange={(e) => setFormulario({ ...formulario, correo: e.target.value })}
            />
            <CampoTexto
              etiqueta="Clave inicial"
              type="password"
              autoComplete="new-password"
              required
              minLength={4}
              maxLength={72}
              value={formulario.clave}
              onChange={(e) => setFormulario({ ...formulario, clave: e.target.value })}
            />
            {roles.length > 0 ? (
              <Selector
                etiqueta="Rol"
                opciones={roles}
                value={formulario.rol || roles[0]}
                onChange={(e) => setFormulario({ ...formulario, rol: e.target.value })}
              />
            ) : (
              <Alerta variante="info">
                Se necesita el permiso roles:leer para elegir un rol.
              </Alerta>
            )}
            <Boton type="submit" disabled={guardando || roles.length === 0}>
              {guardando ? "Guardando..." : "Crear usuario"}
            </Boton>
          </form>
        </Tarjeta>
      )}
    </div>
  )
}
