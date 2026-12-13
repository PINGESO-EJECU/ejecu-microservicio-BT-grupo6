import type { components } from "../../tipos-api"

export type Usuario = components["schemas"]["Usuario"]
export type NuevoUsuario = components["schemas"]["EntradaCrearUsuarioBody"]
export type CambiosUsuario = components["schemas"]["EntradaActualizarUsuarioBody"]
type Rol = components["schemas"]["Rol"]
type ErrorApi = components["schemas"]["ErrorModel"]

const mensajes: Record<number, string> = {
  401: "Inicia sesión para gestionar usuarios.",
  403: "No tienes permiso para esta operación.",
  409: "Ya existe un usuario con ese correo.",
}

function url(baseUrl: string, ruta: string) {
  // Sin regex para quitar la barra final: evita el backtracking.
  const base = baseUrl.endsWith("/") ? baseUrl.slice(0, -1) : baseUrl
  return `${base}${ruta}`
}

async function leer<T>(respuesta: Response, porDefecto: string): Promise<T> {
  if (!respuesta.ok) {
    const error = (await respuesta.json().catch(() => ({}))) as ErrorApi
    // En 422 el detalle explica qué campo falló; en el resto, un mensaje propio.
    const detalle =
      respuesta.status === 422 ? (error.errors?.[0]?.message ?? error.detail) : undefined
    throw new Error(detalle ?? mensajes[respuesta.status] ?? error.detail ?? porDefecto)
  }
  return (await respuesta.json()) as T
}

/** Exige `usuarios:leer`. */
export async function listarUsuarios(
  baseUrl: string,
  signal?: AbortSignal,
): Promise<Usuario[]> {
  const respuesta = await fetch(url(baseUrl, "/api/usuarios"), {
    credentials: "include",
    signal,
  })
  return (
    (await leer<Usuario[] | null>(respuesta, "No se pudieron consultar los usuarios.")) ??
    []
  )
}

/** Nombres de los roles para elegir uno al crear o editar. Exige `roles:leer`. */
export async function listarNombresDeRoles(
  baseUrl: string,
  signal?: AbortSignal,
): Promise<string[]> {
  const respuesta = await fetch(url(baseUrl, "/api/roles"), {
    credentials: "include",
    signal,
  })
  const roles =
    (await leer<Rol[] | null>(respuesta, "No se pudieron consultar los roles.")) ?? []
  return roles.map((rol) => rol.nombre)
}

/** Exige `usuarios:crear`. La clave viaja solo en este cuerpo y Identidad guarda su hash. */
export async function crearUsuario(
  baseUrl: string,
  datos: NuevoUsuario,
): Promise<Usuario> {
  const respuesta = await fetch(url(baseUrl, "/api/usuarios"), {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(datos),
  })
  return leer<Usuario>(respuesta, "No se pudo crear el usuario.")
}

/** Exige `usuarios:editar`. */
export async function actualizarUsuario(
  baseUrl: string,
  id: string,
  cambios: CambiosUsuario,
): Promise<Usuario> {
  const respuesta = await fetch(url(baseUrl, `/api/usuarios/${encodeURIComponent(id)}`), {
    method: "PATCH",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(cambios),
  })
  return leer<Usuario>(respuesta, "No se pudo actualizar el usuario.")
}
