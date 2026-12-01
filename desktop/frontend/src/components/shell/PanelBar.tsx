import type { ReactNode } from "react";

/** Cabecera de una pestaña: qué se ve, en una línea, y sus acciones a la derecha. */
export function PanelBar({ text, children }: { text: ReactNode; children?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
      <p className="max-w-[90ch] min-w-60 flex-1 text-[0.8125rem] text-muted-foreground">{text}</p>
      {children && <div className="flex flex-wrap items-center gap-2">{children}</div>}
    </div>
  );
}
