import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import { http, HttpResponse } from "msw"
import { describe, expect, test, vi } from "vitest"
import { usarServidorSimulado } from "../../pruebas/servidor-simulado"
import { InicioSesion } from "./inicio-sesion"

const servidor = usarServidorSimulado()

function completar(correo: string, clave: string) {
  fireEvent.change(screen.getByLabelText(/correo electrónico/i), {
    target: { value: correo },
  })
  fireEvent.change(screen.getByLabelText(/contraseña/i), { target: { value: clave } })
  fireEvent.click(screen.getByRole("button", { name: /ingresar/i }))
}

describe("InicioSesion", () => {
  test("entrega la sesión y limpia la clave", async () => {
    const alIniciarSesion = vi.fn()
    render(<InicioSesion baseUrl="" alIniciarSesion={alIniciarSesion} />)
    completar("operador@base-tecnica.test", "demo")

    await waitFor(() => expect(alIniciarSesion).toHaveBeenCalledOnce())
    expect(alIniciarSesion.mock.calls[0][0]).toMatchObject({ rol: "operador" })
    expect((screen.getByLabelText(/contraseña/i) as HTMLInputElement).value).toBe("")
  })

  test("muestra el detalle del 401", async () => {
    render(<InicioSesion baseUrl="" />)
    completar("operador@base-tecnica.test", "mala")
    expect((await screen.findByRole("alert")).textContent).toContain("no son correctos")
  })

  test("usa la URL base del gateway y tolera la barra final", async () => {
    let ruta = ""
    servidor.use(
      http.post("*/api/sesiones", ({ request }) => {
        ruta = new URL(request.url).pathname
        return HttpResponse.json({}, { status: 500 })
      }),
    )
    render(<InicioSesion baseUrl="/identidad/" />)
    completar("a@b.cl", "x")

    expect((await screen.findByRole("alert")).textContent).toContain(
      "No se pudo iniciar sesión",
    )
    expect(ruta).toBe("/identidad/api/sesiones")
  })
})
