import type { components } from "../../tipos-api"

export type Sesion = components["schemas"]["Sesion"]

function url(baseUrl: string, ruta: string) {
  // Sin regex para quitar la barra final: evita el backtracking.
  const base = baseUrl.endsWith("/") ? baseUrl.slice(0, -1) : baseUrl
  return `${base}${ruta}`
}

/** Devuelve la sesión de la cookie `sesion`, o null si no hay una vigente (401). */
export async function consultarSesionActual(
  baseUrl: string,
  signal?: AbortSignal,
): Promise<Sesion | null> {
  const respuesta = await fetch(url(baseUrl, "/api/sesiones/actual"), {
    credentials: "include",
    signal,
  })
  if (respuesta.status === 401) {
    return null
  }
  if (!respuesta.ok) {
    throw new Error("No se pudo consultar la sesión.")
  }
  return (await respuesta.json()) as Sesion
}

/** Pide a Identidad que borre la cookie `sesion`. */
export async function cerrarSesion(baseUrl: string): Promise<void> {
  const respuesta = await fetch(url(baseUrl, "/api/sesiones"), {
    method: "DELETE",
    credentials: "include",
  })
  if (!respuesta.ok) {
    throw new Error("No se pudo cerrar la sesión.")
  }
}
