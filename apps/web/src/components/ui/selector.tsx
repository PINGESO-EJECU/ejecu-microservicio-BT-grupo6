import type { SelectHTMLAttributes } from "react"

export interface PropiedadesSelector extends SelectHTMLAttributes<HTMLSelectElement> {
  etiqueta: string
  opciones: readonly string[]
}

export function Selector({ etiqueta, opciones, className = "", ...props }: PropiedadesSelector) {
  return (
    <label className="ui-campo">
      <span className="ui-etiqueta">{etiqueta}</span>
      <select className={`ui-input ${className}`.trim()} {...props}>
        {opciones.map((opcion) => (
          <option key={opcion} value={opcion}>
            {opcion}
          </option>
        ))}
      </select>
    </label>
  )
}
