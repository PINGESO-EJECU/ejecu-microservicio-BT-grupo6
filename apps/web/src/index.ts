// Microcomponentes de la Base Técnica (Grupo 6) para que los compongan los grupos cliente.
// Cada uno recibe por props el origen de Identidad (`baseUrl`): vacío para el mismo origen o
// el prefijo del gateway, por ejemplo "/identidad". La sesión viaja en la cookie `sesion`.
// Los estilos se importan una vez: import "@pingeso-ejecu/base-tecnica-ui/estilos.css"

export { InicioSesion } from "./componentes/inicio-sesion/inicio-sesion"
export type { PropiedadesInicioSesion } from "./componentes/inicio-sesion/inicio-sesion"
export { iniciarSesion } from "./componentes/inicio-sesion/inicio-sesion.api"
export type { CredencialesInicioSesion } from "./componentes/inicio-sesion/inicio-sesion.api"

export { SesionActual } from "./componentes/sesion-actual/sesion-actual"
export type { PropiedadesSesionActual } from "./componentes/sesion-actual/sesion-actual"
export {
  cerrarSesion,
  consultarSesionActual,
} from "./componentes/sesion-actual/sesion-actual.api"
export type { Sesion } from "./componentes/sesion-actual/sesion-actual.api"

export { GestionUsuarios } from "./componentes/gestion-usuarios/gestion-usuarios"
export type { PropiedadesGestionUsuarios } from "./componentes/gestion-usuarios/gestion-usuarios"
export type {
  CambiosUsuario,
  NuevoUsuario,
  Usuario,
} from "./componentes/gestion-usuarios/gestion-usuarios.api"

export { ListaRoles } from "./componentes/lista-roles/lista-roles"
export type { PropiedadesListaRoles } from "./componentes/lista-roles/lista-roles"
export type { Rol } from "./componentes/lista-roles/lista-roles.api"
