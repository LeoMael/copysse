import type { ReactNode } from "react";

interface Props {
  /** Ayuda a la izquierda: qué falta o qué va a pasar ("Marca al menos una conversación."). */
  hint?: ReactNode;
  /** Acciones a la derecha; la principal, la última. */
  children: ReactNode;
  label?: string;
}

/**
 * Barra de acciones de un formulario largo: se queda pegada abajo, dentro de <main>, para que el botón
 * principal se vea siempre. Debe ser hija directa de la columna de la pantalla (no de una tarjeta): solo
 * puede pegarse mientras su contenedor está a la vista. Un botón de envío fuera del <form> se une a él
 * con el atributo `form`.
 */
export function ActionBar({ hint, children, label = "Acciones" }: Props) {
  return (
    <div className="pointer-events-none sticky shrink-0 bottom-0 z-10 -mb-4 bg-linear-to-t from-background from-60% to-transparent pb-4 pt-3">
      <div role="group" aria-label={label}
        className="pointer-events-auto flex flex-wrap items-center justify-end gap-2 rounded-lg border border-border bg-surface px-4 py-3 shadow-md">
        {hint && <div className="mr-auto min-w-0 text-[0.8125rem] text-muted-foreground" aria-live="polite">{hint}</div>}
        {children}
      </div>
    </div>
  );
}
