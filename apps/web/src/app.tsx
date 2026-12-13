import { useEffect, useState } from "react"
import { Alerta } from "./components/ui"
import { InicioSesion } from "./componentes/inicio-sesion/inicio-sesion"
import { SesionActual } from "./componentes/sesion-actual/sesion-actual"
import {
  consultarSesionActual,
  type Sesion,
} from "./componentes/sesion-actual/sesion-actual.api"
import { AppShell } from "./features/shell/app-shell"

// La app de desarrollo se sirve junto a Identidad: el spa-server reenvía /api al backend.
const BASE_IDENTIDAD = ""

export function App() {
  const [sesion, setSesion] = useState<Sesion | null>(null)
  const [verificando, setVerificando] = useState(true)

  useEffect(() => {
    void consultarSesionActual(BASE_IDENTIDAD)
      .then((datos) => setSesion(datos))
      .catch(() => setSesion(null))
      .finally(() => setVerificando(false))
  }, [])

  let contenido
  if (verificando) {
    contenido = (
      <main style={{ flex: 1, padding: "2rem" }}>
        <Alerta variante="info">Verificando sesión...</Alerta>
      </main>
    )
  } else if (sesion) {
    contenido = <AppShell sesion={sesion} baseIdentidad={BASE_IDENTIDAD} />
  } else {
    contenido = (
      <main style={{ flex: 1, padding: "2rem" }}>
        <div style={{ maxWidth: "400px", margin: "2rem auto" }}>
          <InicioSesion baseUrl={BASE_IDENTIDAD} alIniciarSesion={setSesion} />
        </div>
      </main>
    )
  }

  return (
    <div
      className="base-tecnica-ui"
      style={{
        minHeight: "100vh",
        display: "flex",
        flexDirection: "column",
        backgroundColor: "var(--color-fondo)",
      }}
    >
      <header
        style={{
          backgroundColor: "var(--color-superficie)",
          borderBottom: "1px solid var(--color-borde)",
          padding: "1rem 2rem",
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          flexWrap: "wrap",
          gap: "1rem",
        }}
      >
        <h1 style={{ margin: 0, fontSize: "1.25rem" }}>Base técnica · Grupo 6</h1>
        {sesion && (
          <SesionActual
            key={sesion.id}
            baseUrl={BASE_IDENTIDAD}
            alCerrarSesion={() => setSesion(null)}
          />
        )}
      </header>

      {contenido}
    </div>
  )
}
