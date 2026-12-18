import { fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import { http, HttpResponse } from "msw"
import { describe, expect, test } from "vitest"
import {
  iniciarSesionSimulada,
  usarServidorSimulado,
} from "../../pruebas/servidor-simulado"
import { GestionUsuarios } from "./gestion-usuarios"

const servidor = usarServidorSimulado()
const todos = ["roles:leer", "usuarios:crear", "usuarios:editar", "usuarios:leer"]

function fila(correo: string) {
  return screen.getByRole("cell", { name: correo }).closest("tr") as HTMLElement
}

describe("GestionUsuarios", () => {
  test("crea un usuario con el rol elegido", async () => {
    await iniciarSesionSimulada()
    render(<GestionUsuarios baseUrl="" permisos={todos} />)
    await screen.findByRole("cell", { name: "ana@base-tecnica.test" })

    fireEvent.change(screen.getByLabelText("Nombre"), {
      target: { value: "Carla Nueva" },
    })
    fireEvent.change(screen.getByLabelText("Correo"), {
      target: { value: "carla@base-tecnica.test" },
    })
    fireEvent.change(screen.getByLabelText("Clave inicial"), {
      target: { value: "clave-1234" },
    })
    fireEvent.change(screen.getByLabelText("Rol"), { target: { value: "invitado" } })
    fireEvent.click(screen.getByRole("button", { name: /crear usuario/i }))

    await screen.findByRole("cell", { name: "carla@base-tecnica.test" })
    expect(
      within(fila("carla@base-tecnica.test")).getByLabelText(/rol de/i),
    ).toHaveProperty("value", "invitado")
    expect((screen.getByLabelText("Nombre") as HTMLInputElement).value).toBe("")
  })

  test("reintenta el alta con la misma Idempotency-Key tras un corte de red", async () => {
    const claves: (string | null)[] = []
    servidor.use(
      http.post("*/api/usuarios", ({ request }) => {
        claves.push(request.headers.get("Idempotency-Key"))
        // El primer intento se corta; los siguientes siguen al servidor simulado.
        return claves.length === 1 ? HttpResponse.error() : undefined
      }),
    )
    await iniciarSesionSimulada()
    render(<GestionUsuarios baseUrl="" permisos={todos} />)
    await screen.findByRole("cell", { name: "ana@base-tecnica.test" })

    fireEvent.change(screen.getByLabelText("Nombre"), { target: { value: "Dani Red" } })
    fireEvent.change(screen.getByLabelText("Correo"), {
      target: { value: "dani@base-tecnica.test" },
    })
    fireEvent.change(screen.getByLabelText("Clave inicial"), {
      target: { value: "clave-1234" },
    })
    fireEvent.click(screen.getByRole("button", { name: /crear usuario/i }))
    await screen.findByRole("alert")
    fireEvent.click(screen.getByRole("button", { name: /crear usuario/i }))

    await screen.findByRole("cell", { name: "dani@base-tecnica.test" })
    expect(claves).toHaveLength(2)
    expect(claves[0]).toBeTruthy()
    expect(claves[1]).toBe(claves[0])
  })

  test("desactiva y cambia el rol de un usuario", async () => {
    await iniciarSesionSimulada()
    render(<GestionUsuarios baseUrl="" permisos={todos} />)
    await screen.findByRole("cell", { name: "bruno@base-tecnica.test" })

    fireEvent.click(
      screen.getByRole("button", { name: "Desactivar bruno@base-tecnica.test" }),
    )
    await waitFor(() =>
      expect(fila("bruno@base-tecnica.test").textContent).toContain("Inactivo"),
    )

    fireEvent.change(screen.getByLabelText("Rol de bruno@base-tecnica.test"), {
      target: { value: "administrador" },
    })
    await waitFor(() =>
      expect(screen.getByLabelText("Rol de bruno@base-tecnica.test")).toHaveProperty(
        "value",
        "administrador",
      ),
    )
  })

  test("solo lectura sin usuarios:crear ni usuarios:editar", async () => {
    await iniciarSesionSimulada()
    render(<GestionUsuarios baseUrl="" permisos={["usuarios:leer"]} />)
    await screen.findByRole("cell", { name: "ana@base-tecnica.test" })

    expect(screen.queryByRole("button")).toBeNull()
    expect(screen.queryByRole("combobox")).toBeNull()
    expect(screen.queryByText(/nuevo usuario/i)).toBeNull()
  })

  test("muestra el conflicto al repetir un correo", async () => {
    await iniciarSesionSimulada()
    render(<GestionUsuarios baseUrl="" permisos={todos} />)
    await screen.findByRole("cell", { name: "ana@base-tecnica.test" })

    fireEvent.change(screen.getByLabelText("Nombre"), { target: { value: "Otra Ana" } })
    fireEvent.change(screen.getByLabelText("Correo"), {
      target: { value: "ana@base-tecnica.test" },
    })
    fireEvent.change(screen.getByLabelText("Clave inicial"), {
      target: { value: "clave-1234" },
    })
    fireEvent.click(screen.getByRole("button", { name: /crear usuario/i }))

    expect((await screen.findByRole("alert")).textContent).toContain(
      "Ya existe un usuario",
    )
  })

  test("sin roles:leer lista usuarios pero no deja crear", async () => {
    await iniciarSesionSimulada()
    servidor.use(http.get("*/api/roles", () => HttpResponse.json({}, { status: 403 })))
    render(<GestionUsuarios baseUrl="" permisos={todos} />)
    await screen.findByRole("cell", { name: "ana@base-tecnica.test" })

    expect(screen.getByText(/se necesita el permiso roles:leer/i)).toBeTruthy()
    expect(screen.getByRole("button", { name: /crear usuario/i })).toHaveProperty(
      "disabled",
      true,
    )
  })

  test("muestra el error de validación 422", async () => {
    await iniciarSesionSimulada()
    servidor.use(
      http.post("*/api/usuarios", () =>
        HttpResponse.json(
          { status: 422, errors: [{ message: "la clave supera 72 bytes" }] },
          { status: 422 },
        ),
      ),
    )
    render(<GestionUsuarios baseUrl="" permisos={todos} />)
    await screen.findByRole("cell", { name: "ana@base-tecnica.test" })

    fireEvent.change(screen.getByLabelText("Nombre"), { target: { value: "X" } })
    fireEvent.change(screen.getByLabelText("Correo"), {
      target: { value: "x@base-tecnica.test" },
    })
    fireEvent.change(screen.getByLabelText("Clave inicial"), {
      target: { value: "clave-1234" },
    })
    fireEvent.click(screen.getByRole("button", { name: /crear usuario/i }))

    expect((await screen.findByRole("alert")).textContent).toContain("72 bytes")
  })
})
