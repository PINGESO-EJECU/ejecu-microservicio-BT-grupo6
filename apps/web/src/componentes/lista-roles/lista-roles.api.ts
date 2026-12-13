import type { components } from "../../tipos-api"

export type Rol = components["schemas"]["Rol"]
type ErrorApi = components["schemas"]["ErrorModel"]

const mensajes: Record<number, string> = {
  401: "Inicia sesión para ver los roles.",
  403: "No tienes el permiso roles:leer.",
}

/** Roles y sus permisos. Exige el permiso `roles:leer`. */
export async function listarRoles(baseUrl: string, signal?: AbortSignal): Promise<Rol[]> {
  const respuesta = await fetch(`${baseUrl.replace(/\/+$/, "")}/api/roles`, {
    credentials: "include",
    signal,
  })
  if (!respuesta.ok) {
    const error = (await respuesta.json().catch(() => ({}))) as ErrorApi
    throw new Error(
      mensajes[respuesta.status] ?? error.detail ?? "No se pudieron consultar los roles.",
    )
  }
  return ((await respuesta.json()) as Rol[] | null) ?? []
}
