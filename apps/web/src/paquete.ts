// Entrada del build del paquete: suma los estilos (que Vite extrae a estilos.css) a lo que
// exporta index.ts. Los tipos se generan desde index.ts, que no importa CSS.
import "./components/ui/ui.css"

export * from "./index"
