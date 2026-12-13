import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, test } from "vitest"
import type { Sesion } from "../../componentes/sesion-actual/sesion-actual.api"
import { AppShell } from "./app-shell"

afterEach(() => {
  cleanup()
})

const sesionConPermisos: Sesion = {
  id: "11111111-1111-1111-1111-111111111111",
  correo: "operador@base-tecnica.test",
  nombre: "Operador Demo",
  rol: "operador",
  permisos: ["catalogo:operar", "sesiones:leer", "usuarios:leer"],
}

describe("AppShell de composición", () => {
  test("lista los paquetes de los grupos de Ejecución en la barra lateral", () => {
    render(<AppShell sesion={sesionConPermisos} />)

    for (const grupo of [1, 2, 3, 4, 5, 7, 8, 9]) {
      expect(
        screen.getByRole("button", { name: new RegExp(`Grupo ${grupo} ·`) }),
      ).toBeTruthy()
    }
  })

  test("permite navegar entre los módulos registrados en la barra lateral", () => {
    render(<AppShell sesion={sesionConPermisos} />)

    expect(screen.getByRole("heading", { name: /panel general/i })).toBeTruthy()

    const botonModulo = screen.getByRole("button", { name: /grupo 2 · catálogo/i })
    fireEvent.click(botonModulo)

    expect(screen.getByRole("heading", { name: /^catálogo$/i })).toBeTruthy()
    expect(screen.getByText(/contenedor listo para montar/i)).toBeTruthy()
  })

  test("bloquea el acceso si el usuario no tiene el permiso requerido", () => {
    const sesionLimitada: Sesion = { ...sesionConPermisos, permisos: ["sesiones:leer"] }
    render(<AppShell sesion={sesionLimitada} />)

    const botonUsuarios = screen.getByRole("button", { name: /usuarios y roles/i })
    fireEvent.click(botonUsuarios)

    const alerta = screen.getByRole("alert")
    expect(alerta.textContent).toContain("usuarios:leer")
  })
})
