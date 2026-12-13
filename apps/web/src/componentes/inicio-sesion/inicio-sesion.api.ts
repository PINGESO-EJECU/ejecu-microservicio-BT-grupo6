import type { components } from "../../tipos-api"

export type CredencialesInicioSesion = components["schemas"]["EntradaInicioSesionBody"]
export type Sesion = components["schemas"]["Sesion"]
type ErrorApi = components["schemas"]["ErrorModel"]

/**
 * Inicia sesión en Identidad. La respuesta deja la cookie `sesion` (HttpOnly) en el navegador;
 * el token nunca pasa por JavaScript.
 */
export async function iniciarSesion(
  baseUrl: string,
  credenciales: CredencialesInicioSesion,
): Promise<Sesion> {
  const respuesta = await fetch(`${baseUrl.replace(/\/+$/, "")}/api/sesiones`, {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(credenciales),
  })

  if (!respuesta.ok) {
    const error = (await respuesta.json().catch(() => ({}))) as ErrorApi
    throw new Error(
      error.detail ??
        (respuesta.status === 401
          ? "Correo o clave incorrectos."
          : "No se pudo iniciar sesión. Intenta de nuevo."),
    )
  }
  return (await respuesta.json()) as Sesion
}
