import { useCallback, useEffect, useState } from "react"
import {
  actualizarUsuario,
  crearUsuario,
  listarNombresDeRoles,
  listarUsuarios,
  type CambiosUsuario,
  type NuevoUsuario,
  type Usuario,
} from "./gestion-usuarios.api"

export function useGestionUsuarios(baseUrl: string) {
  const [usuarios, setUsuarios] = useState<Usuario[]>([])
  const [roles, setRoles] = useState<string[]>([])
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [guardando, setGuardando] = useState(false)

  const cargar = useCallback(
    async (signal?: AbortSignal) => {
      setCargando(true)
      try {
        const [lista, nombres] = await Promise.all([
          listarUsuarios(baseUrl, signal),
          // Sin roles:leer igual se listan los usuarios; solo no se puede elegir rol.
          listarNombresDeRoles(baseUrl, signal).catch(() => [] as string[]),
        ])
        setUsuarios(lista)
        setRoles(nombres)
        setError(null)
      } catch (err) {
        if (!signal?.aborted) {
          setError(
            err instanceof Error ? err.message : "No se pudieron consultar los usuarios.",
          )
        }
      } finally {
        if (!signal?.aborted) setCargando(false)
      }
    },
    [baseUrl],
  )

  useEffect(() => {
    const controlador = new AbortController()
    void cargar(controlador.signal)
    return () => controlador.abort()
  }, [cargar])

  async function ejecutar(operacion: () => Promise<Usuario>, reemplaza?: string) {
    setGuardando(true)
    setError(null)
    try {
      const usuario = await operacion()
      setUsuarios((actuales) =>
        reemplaza
          ? actuales.map((u) => (u.id === reemplaza ? usuario : u))
          : [...actuales, usuario],
      )
      return true
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo guardar el cambio.")
      return false
    } finally {
      setGuardando(false)
    }
  }

  return {
    usuarios,
    roles,
    cargando,
    guardando,
    error,
    crear: (datos: NuevoUsuario) => ejecutar(() => crearUsuario(baseUrl, datos)),
    actualizar: (id: string, cambios: CambiosUsuario) =>
      ejecutar(() => actualizarUsuario(baseUrl, id, cambios), id),
  }
}
