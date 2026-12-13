// tsc no copia los .d.ts escritos a mano: el de tipos-api lo generó openapi-typescript.
import { copyFileSync } from "node:fs"

copyFileSync("src/tipos-api.d.ts", "paquete/tipos/tipos-api.d.ts")
