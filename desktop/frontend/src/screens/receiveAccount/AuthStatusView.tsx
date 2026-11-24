import type { Line } from "../../bridge/types";
import { LineList } from "../../components/LineList";

/** El estado local de la cuenta (las líneas del backend tal cual, sin «verificado»). */
export function AuthStatusView({ lines }: { lines: Line[] }) {
  return (
    <section className="flex flex-col gap-2 rounded-lg border border-border bg-surface-muted/60 p-4" aria-label="Estado">
      <LineList lines={lines} />
      <p className="text-xs text-muted-foreground">Es lo que dice la herramienta en este equipo; no comprueba la llave con el servicio.</p>
    </section>
  );
}
