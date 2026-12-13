import { useEffect, useState } from "react"
import { listarRoles, type Rol } from "./lista-roles.api"

export function useListaRoles(baseUrl: string) {
  const [roles, setRoles] = useState<Rol[]>([])
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const controlador = new AbortController()
    setCargando(true)
    listarRoles(baseUrl, controlador.signal)
      .then((datos) => {
        setRoles(datos)
        setError(null)
      })
      .catch((err: unknown) => {
        if (!controlador.signal.aborted) {
          setError(
            err instanceof Error ? err.message : "No se pudieron consultar los roles.",
          )
        }
      })
      .finally(() => {
        if (!controlador.signal.aborted) setCargando(false)
      })
    return () => controlador.abort()
  }, [baseUrl])

  return { roles, cargando, error }
}
