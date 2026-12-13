import { render, screen } from "@testing-library/react"
import { http, HttpResponse } from "msw"
import { describe, expect, test } from "vitest"
import {
  iniciarSesionSimulada,
  usarServidorSimulado,
} from "../../pruebas/servidor-simulado"
import { ListaRoles } from "./lista-roles"

const servidor = usarServidorSimulado()

describe("ListaRoles", () => {
  test("lista cada rol con sus permisos", async () => {
    await iniciarSesionSimulada()
    render(<ListaRoles baseUrl="" />)

    const administrador = await screen.findByRole("rowheader", { name: "administrador" })
    expect(administrador.closest("tr")?.textContent).toContain("usuarios:crear")
    expect(
      screen.getByRole("rowheader", { name: "invitado" }).closest("tr")?.textContent,
    ).toContain("Sin permisos")
  })

  test("explica el 403", async () => {
    servidor.use(
      http.get("*/api/roles", () => HttpResponse.json({ status: 403 }, { status: 403 })),
    )
    render(<ListaRoles baseUrl="" />)
    expect((await screen.findByRole("alert")).textContent).toContain("roles:leer")
  })
})
