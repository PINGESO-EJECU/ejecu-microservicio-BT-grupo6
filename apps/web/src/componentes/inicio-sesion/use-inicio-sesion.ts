import { useState, type SubmitEvent } from "react"
import { iniciarSesion, type Sesion } from "./inicio-sesion.api"

export function useInicioSesion(
  baseUrl: string,
  alIniciarSesion?: (sesion: Sesion) => void,
) {
  // Sin valores precargados: la app publicada no debe sugerir credenciales.
  const [correo, setCorreo] = useState("")
  const [clave, setClave] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [cargando, setCargando] = useState(false)

  async function enviar(evento: SubmitEvent<HTMLFormElement>) {
    evento.preventDefault()
    setError(null)
    setCargando(true)
    try {
      const sesion = await iniciarSesion(baseUrl, { correo, clave })
      setClave("")
      alIniciarSesion?.(sesion)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error inesperado al iniciar sesión.")
    } finally {
      setCargando(false)
    }
  }

  return { correo, setCorreo, clave, setClave, error, cargando, enviar }
}
