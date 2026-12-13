import type { ReactNode } from "react"
import { GestionUsuarios } from "../../componentes/gestion-usuarios/gestion-usuarios"
import { ListaRoles } from "../../componentes/lista-roles/lista-roles"
import type { Sesion } from "../../componentes/sesion-actual/sesion-actual.api"

export interface ContextoModulo {
  sesion: Sesion
  /** Origen de Identidad que reciben los microcomponentes. */
  baseIdentidad: string
}

export interface DefinicionModulo {
  id: string
  nombre: string
  grupo: string
  descripcion: string
  permisoRequerido?: string
  renderizar?: (contexto: ContextoModulo) => ReactNode
}

export const MODULOS_CURSO: DefinicionModulo[] = [
  {
    id: "inicio",
    nombre: "Panel general",
    grupo: "Grupo 6 · Base técnica",
    descripcion:
      "Estado de la sesión activa, permisos asignados y disponibilidad de módulos.",
  },
  {
    id: "identidad",
    nombre: "Usuarios y roles",
    grupo: "Grupo 6 · Base técnica",
    descripcion: "Administración centralizada de cuentas, roles y permisos del sistema.",
    permisoRequerido: "usuarios:leer",
    renderizar: ({ sesion, baseIdentidad }) => (
      <div style={{ display: "grid", gap: "1rem" }}>
        <GestionUsuarios baseUrl={baseIdentidad} permisos={sesion.permisos} />
        {sesion.permisos.includes("roles:leer") && <ListaRoles baseUrl={baseIdentidad} />}
      </div>
    ),
  },
  {
    id: "paquete-1",
    nombre: "Módulo académico",
    grupo: "Paquete externo · Pendiente de montaje",
    descripcion: "Espacio reservado para el microcomponente de gestión académica.",
  },
  {
    id: "paquete-2",
    nombre: "Módulo operativo",
    grupo: "Paquete externo · Pendiente de montaje",
    descripcion: "Espacio reservado para el microcomponente de operaciones del curso.",
  },
]
