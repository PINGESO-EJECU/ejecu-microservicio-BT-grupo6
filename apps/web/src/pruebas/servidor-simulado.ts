import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll } from "vitest"
import { cleanup } from "@testing-library/react"
import { iniciarSesion } from "../componentes/inicio-sesion/inicio-sesion.api"
import { manejadores, reiniciarDatosSimulados } from "../mocks/manejadores"

/** Levanta MSW con los manejadores simulados y lo limpia entre pruebas. */
export function usarServidorSimulado() {
  const servidor = setupServer(...manejadores)
  beforeAll(() => servidor.listen())
  afterEach(() => {
    cleanup()
    servidor.resetHandlers()
    reiniciarDatosSimulados()
  })
  afterAll(() => servidor.close())
  return servidor
}

/** Inicia la sesión simulada como lo haría el navegador antes de montar un componente. */
export async function iniciarSesionSimulada(baseUrl = "") {
  await iniciarSesion(baseUrl, { correo: "operador@base-tecnica.test", clave: "demo" })
}
