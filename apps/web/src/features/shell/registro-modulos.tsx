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
  // Paquetes de Ejecución. permisoRequerido solo se declara cuando el permiso ya existe en
  // Identidad; Boleta e Historial lo agregan junto con su migración de permisos.
  {
    id: "boleta",
    nombre: "Boleta y anulación",
    grupo: "Grupo 1 · Boleta",
    descripcion: "Emisión, consulta y anulación de boletas de venta.",
  },
  {
    id: "catalogo",
    nombre: "Catálogo",
    grupo: "Grupo 2 · Catálogo",
    descripcion:
      "Productos publicados para la venta, con sus categorías y el stock disponible.",
    permisoRequerido: "catalogo:operar",
  },
  {
    id: "productos",
    nombre: "Productos",
    grupo: "Grupo 3 · Productos",
    descripcion: "Registro maestro de productos y sus categorías.",
  },
  {
    id: "historial-inventario",
    nombre: "Historial e inventario",
    grupo: "Grupo 4 · Historial e inventario",
    descripcion:
      "Historial de ventas con filtros, inventario restante, cortes de inventario y reportes.",
  },
  {
    id: "ranking",
    nombre: "Ranking y rentabilidad",
    grupo: "Grupo 5 · Ranking",
    descripcion:
      "Productos más vendidos y rentabilidad a partir de las ventas registradas.",
    // Ranking consulta Registro de ventas reenviando el JWT del usuario.
    permisoRequerido: "ventas:consultar",
  },
  {
    id: "iva",
    nombre: "IVA y exportación",
    grupo: "Grupo 7 · IVA y exportación",
    descripcion:
      "Resumen mensual del IVA de las ventas registradas y su exportación a Excel.",
    permisoRequerido: "iva:consultar",
  },
  {
    id: "stock",
    nombre: "Stock",
    grupo: "Grupo 8 · Stock",
    descripcion:
      "Existencias, entradas, salidas y ajustes de inventario con su historial.",
    permisoRequerido: "stock:consultar",
  },
  {
    id: "registro-ventas",
    nombre: "Registro de ventas",
    grupo: "Grupo 9 · Registro de ventas",
    descripcion: "Registro de ventas con su detalle, montos y medio de pago.",
    permisoRequerido: "ventas:consultar",
  },
]
