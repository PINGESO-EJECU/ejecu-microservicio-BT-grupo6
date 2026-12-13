import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

// Build del paquete npm de microcomponentes (DAS, sección 3): solo src/index.ts, sin la app de
// desarrollo ni los mocks. React queda como peerDependency para que la app que compone use una
// sola instancia.
export default defineConfig({
  plugins: [react()],
  publicDir: false,
  build: {
    outDir: "paquete",
    emptyOutDir: true,
    sourcemap: true,
    lib: {
      entry: "src/paquete.ts",
      formats: ["es"],
      fileName: () => "base-tecnica-ui.js",
      cssFileName: "estilos",
    },
    rolldownOptions: { external: ["react", "react-dom", "react/jsx-runtime"] },
  },
})
