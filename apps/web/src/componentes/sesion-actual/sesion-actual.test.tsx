import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import { http, HttpResponse } from "msw"
import { describe, expect, test, vi } from "vitest"
import {
  iniciarSesionSimulada,
  usarServidorSimulado,
} from "../../pruebas/servidor-simulado"
import { SesionActual } from "./sesion-actual"

const servidor = usarServidorSimulado()

describe("SesionActual", () => {
  test("muestra correo, rol y permisos, y cierra la sesión", async () => {
    await iniciarSesionSimulada("/identidad")
    const alCerrarSesion = vi.fn()
    render(
      <SesionActual
        baseUrl="/identidad"
        mostrarPermisos
        alCerrarSesion={alCerrarSesion}
      />,
    )

    expect(await screen.findByText("Operador Demo")).toBeTruthy()
    expect(screen.getByTitle("operador@base-tecnica.test")).toBeTruthy()
    expect(screen.getByText("operador")).toBeTruthy()
    expect(screen.getByRole("list", { name: /permisos/i }).textContent).toContain(
      "usuarios:leer",
    )

    fireEvent.click(screen.getByRole("button", { name: /cerrar sesión/i }))
    await waitFor(() => expect(alCerrarSesion).toHaveBeenCalledOnce())
    expect(screen.getByText(/no hay una sesión activa/i)).toBeTruthy()
  })

  test("sin nombre en el token muestra el correo", async () => {
    servidor.use(
      http.get("*/api/sesiones/actual", () =>
        HttpResponse.json({
          id: "1",
          correo: "antiguo@base-tecnica.test",
          nombre: "",
          rol: "auditor",
          permisos: [],
        }),
      ),
    )
    render(<SesionActual baseUrl="" />)
    expect(await screen.findByText("antiguo@base-tecnica.test")).toBeTruthy()
  })

  test("sin sesión no ofrece cerrar", async () => {
    render(<SesionActual baseUrl="" />)
    expect(await screen.findByText(/no hay una sesión activa/i)).toBeTruthy()
    expect(screen.queryByRole("button")).toBeNull()
  })

  test("informa si Identidad falla", async () => {
    servidor.use(
      http.get("*/api/sesiones/actual", () => new HttpResponse(null, { status: 503 })),
    )
    render(<SesionActual baseUrl="" />)
    expect((await screen.findByRole("alert")).textContent).toContain(
      "No se pudo consultar",
    )
  })
})
