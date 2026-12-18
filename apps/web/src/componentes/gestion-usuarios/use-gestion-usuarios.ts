import { useCallback, useEffect, useRef, useState } from "react"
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
  // Idempotency-Key del alta en curso: se reutiliza mientras se reenvíen los mismos datos, así un
  // reintento tras un corte de red no crea una segunda cuenta.
  const altaPendiente = useRef<{ datos: string; clave: string } | null>(null)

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
          : // Un alta repetida devuelve la misma cuenta: no se agrega dos veces.
            [...actuales.filter((u) => u.id !== usuario.id), usuario],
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
    crear: async (datos: NuevoUsuario) => {
      const firma = JSON.stringify(datos)
      if (altaPendiente.current?.datos !== firma) {
        altaPendiente.current = { datos: firma, clave: crypto.randomUUID() }
      }
      const { clave } = altaPendiente.current
      const creado = await ejecutar(() => crearUsuario(baseUrl, datos, clave))
      if (creado) altaPendiente.current = null
      return creado
    },
    actualizar: (id: string, cambios: CambiosUsuario) =>
      ejecutar(() => actualizarUsuario(baseUrl, id, cambios), id),
  }
}
