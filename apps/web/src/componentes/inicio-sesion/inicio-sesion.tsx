import { Alerta, Boton, CampoTexto, Tarjeta } from "../../components/ui"
import type { Sesion } from "./inicio-sesion.api"
import { useInicioSesion } from "./use-inicio-sesion"

export interface PropiedadesInicioSesion {
  /** Origen de Identidad, sin `/api`. Vacío para el mismo origen; con el gateway, `"/identidad"`. */
  baseUrl: string
  /** Se llama con la sesión iniciada. La cookie `sesion` ya quedó en el navegador. */
  alIniciarSesion?: (sesion: Sesion) => void
}

export function InicioSesion({
  baseUrl,
  alIniciarSesion,
}: Readonly<PropiedadesInicioSesion>) {
  const { correo, setCorreo, clave, setClave, error, cargando, enviar } = useInicioSesion(
    baseUrl,
    alIniciarSesion,
  )

  return (
    <div className="base-tecnica-ui">
      <Tarjeta aria-label="Inicio de sesión" titulo="Iniciar sesión">
        <form onSubmit={enviar} style={{ display: "grid", gap: "1rem" }}>
          <CampoTexto
            etiqueta="Correo electrónico"
            type="email"
            autoComplete="username"
            required
            value={correo}
            onChange={(e) => setCorreo(e.target.value)}
          />
          <CampoTexto
            etiqueta="Contraseña"
            type="password"
            autoComplete="current-password"
            required
            value={clave}
            onChange={(e) => setClave(e.target.value)}
          />
          {error && <Alerta variante="error">{error}</Alerta>}
          <Boton type="submit" disabled={cargando}>
            {cargando ? "Ingresando..." : "Ingresar"}
          </Boton>
        </form>
      </Tarjeta>
    </div>
  )
}
