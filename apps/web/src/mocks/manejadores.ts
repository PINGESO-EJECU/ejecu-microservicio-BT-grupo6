import { http, HttpResponse } from "msw"
import type { components } from "../tipos-api"

type EntradaLogin = components["schemas"]["EntradaInicioSesionBody"]
type Sesion = components["schemas"]["Sesion"]
type Usuario = components["schemas"]["Usuario"]
type Rol = components["schemas"]["Rol"]
type NuevoUsuario = components["schemas"]["EntradaCrearUsuarioBody"]
type CambiosUsuario = components["schemas"]["EntradaActualizarUsuarioBody"]

// Datos ficticios para la app de desarrollo y las pruebas. No son las cuentas del seed.
const sesionDemo: Sesion = {
  id: "11111111-1111-1111-1111-111111111111",
  correo: "operador@base-tecnica.test",
  nombre: "Operador Demo",
  rol: "operador",
  permisos: [
    "roles:leer",
    "sesiones:leer",
    "usuarios:crear",
    "usuarios:editar",
    "usuarios:leer",
  ],
}

const rolesDemo: Rol[] = [
  {
    id: "22222222-2222-2222-2222-222222222221",
    nombre: "administrador",
    descripcion: "Administra cuentas y roles",
    permisos: ["roles:leer", "usuarios:crear", "usuarios:editar", "usuarios:leer"],
  },
  {
    id: "22222222-2222-2222-2222-222222222222",
    nombre: "operador",
    descripcion: "Opera los servicios",
    permisos: ["roles:leer", "usuarios:leer"],
  },
  {
    id: "22222222-2222-2222-2222-222222222223",
    nombre: "invitado",
    descripcion: "Solo entra",
    permisos: [],
  },
]

function usuariosIniciales(): Usuario[] {
  return [
    {
      id: "33333333-3333-3333-3333-333333333331",
      correo: "ana@base-tecnica.test",
      nombre: "Ana Demo",
      rol: "administrador",
      activo: true,
      creado_en: "2026-12-01T12:00:00Z",
      actualizado_en: "2026-12-01T12:00:00Z",
    },
    {
      id: "33333333-3333-3333-3333-333333333332",
      correo: "bruno@base-tecnica.test",
      nombre: "Bruno Demo",
      rol: "operador",
      activo: true,
      creado_en: "2026-12-01T12:00:00Z",
      actualizado_en: "2026-12-01T12:00:00Z",
    },
  ]
}

let sesionActiva: Sesion | null = null
let usuarios = usuariosIniciales()

/** Vuelve los datos simulados a su estado inicial (entre pruebas). */
export function reiniciarDatosSimulados() {
  sesionActiva = null
  usuarios = usuariosIniciales()
}

function problema(status: number, title: string, detail: string) {
  return HttpResponse.json({ title, status, detail }, { status })
}

const sinSesion = () => problema(401, "Unauthorized", "No hay una sesión activa.")

// "*/api/..." acepta cualquier prefijo: el mismo origen ("") o el del gateway ("/identidad").
export const manejadores = [
  http.post("*/api/sesiones", async ({ request }) => {
    const datos = (await request.json()) as EntradaLogin
    if (datos.correo === "operador@base-tecnica.test" && datos.clave === "demo") {
      sesionActiva = sesionDemo
      return HttpResponse.json(sesionActiva)
    }
    return problema(
      401,
      "Credenciales inválidas",
      "El correo o la contraseña no son correctos.",
    )
  }),

  http.get("*/api/sesiones/actual", () =>
    sesionActiva ? HttpResponse.json(sesionActiva) : sinSesion(),
  ),

  http.delete("*/api/sesiones", () => {
    sesionActiva = null
    return new HttpResponse(null, { status: 204 })
  }),

  http.get("*/api/roles", () =>
    sesionActiva ? HttpResponse.json(rolesDemo) : sinSesion(),
  ),

  http.get("*/api/usuarios", () =>
    sesionActiva ? HttpResponse.json(usuarios) : sinSesion(),
  ),

  http.post("*/api/usuarios", async ({ request }) => {
    if (!sesionActiva) return sinSesion()
    const datos = (await request.json()) as NuevoUsuario
    if (usuarios.some((u) => u.correo === datos.correo)) {
      return problema(409, "Conflict", "El correo ya está registrado.")
    }
    const ahora = new Date().toISOString()
    const usuario: Usuario = {
      id: crypto.randomUUID(),
      correo: datos.correo,
      nombre: datos.nombre,
      rol: datos.rol,
      activo: true,
      creado_en: ahora,
      actualizado_en: ahora,
    }
    usuarios = [...usuarios, usuario]
    return HttpResponse.json(usuario, { status: 201 })
  }),

  http.patch("*/api/usuarios/:id", async ({ params, request }) => {
    if (!sesionActiva) return sinSesion()
    const cambios = (await request.json()) as CambiosUsuario
    const actual = usuarios.find((u) => u.id === params.id)
    if (!actual) return problema(404, "Not Found", "No existe el usuario.")
    const usuario = { ...actual, ...cambios, actualizado_en: new Date().toISOString() }
    usuarios = usuarios.map((u) => (u.id === usuario.id ? usuario : u))
    return HttpResponse.json(usuario)
  }),
]
