import { useEffect, useState } from "react"
import { cerrarSesion, consultarSesionActual, type Sesion } from "./sesion-actual.api"

export function useSesionActual(baseUrl: string, alCerrarSesion?: () => void) {
  const [sesion, setSesion] = useState<Sesion | null>(null)
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const controlador = new AbortController()
    setCargando(true)
    consultarSesionActual(baseUrl, controlador.signal)
      .then((datos) => {
        setSesion(datos)
        setError(null)
      })
      .catch((err: unknown) => {
        if (!controlador.signal.aborted) {
          setError(err instanceof Error ? err.message : "No se pudo consultar la sesión.")
        }
      })
      .finally(() => {
        if (!controlador.signal.aborted) setCargando(false)
      })
    return () => controlador.abort()
  }, [baseUrl])

  async function cerrar() {
    try {
      await cerrarSesion(baseUrl)
      setSesion(null)
      alCerrarSesion?.()
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo cerrar la sesión.")
    }
  }

  return { sesion, cargando, error, cerrar }
}
