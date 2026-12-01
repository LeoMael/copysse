import type { ReactNode } from "react";

interface Props {
  className?: string;
  role?: string;
  "aria-label"?: string;
  children: ReactNode;
}

/**
 * Los apartados de un formulario: uno debajo de otro y, con sitio, en dos columnas (flow-grid, en globals.css), siempre en
 * el orden en que se leen. Los que ocupan las dos llevan `wide` (FlowSection). No es una rejilla de CSS: la barra de
 * acciones (ActionBar) va dentro y en una rejilla no podría pegarse abajo.
 */
export function FlowGrid({ className = "flow-grid", ...props }: Props) {
  return <div className={className} {...props} />;
}

/** Varios apartados seguidos en una sola columna, junto a uno alto. Vacía, no ocupa sitio y el de al lado se ensancha. */
export function FlowStack({ children }: { children: ReactNode }) {
  return <div data-flow-stack="" className="flex min-w-0 flex-col gap-3 empty:hidden">{children}</div>;
}
