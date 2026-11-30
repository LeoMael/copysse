import { Button } from "../../components/ui/button";
import { useHandoffs } from "../../hooks/handoffQueries";
import type { Navigate } from "../types";
import { HandoffList } from "./HandoffList";

/**
 * «En el servidor» en Inicio: los trabajos que siguen en tu servidor (handoff status), cada uno con «Traer de vuelta».
 * «Ver todo» lleva a En tu servidor. Sin ninguno no se enseña nada; si no se pudo mirar, lo dice en una línea.
 */
export function HomeHandoffs({ onNavigate }: { onNavigate: Navigate }) {
  const list = useHandoffs();
  if (list.error) {
    return (
      <section aria-label="En el servidor" className="flex flex-col gap-2">
        <h2 className="text-[13px] font-semibold text-muted-foreground">En el servidor</h2>
        <p role="alert" className="text-[13px] text-warning-foreground">No se pudo mirar el trabajo que tienes en el servidor: {list.error}</p>
      </section>
    );
  }
  const items = list.data ?? [];
  if (items.length === 0) return null;
  return (
    <section aria-label="En el servidor" className="@container flex flex-col gap-3">
      <div className="flex min-h-8 flex-wrap items-center justify-between gap-x-4 gap-y-1">
        <h2 className="text-[13px] font-semibold text-muted-foreground">En el servidor</h2>
        <Button size="sm" variant="link" onClick={() => onNavigate({ screen: "serverContent" })}>Ver todo lo que hay allí</Button>
      </div>
      <HandoffList items={items} onNavigate={onNavigate} />
    </section>
  );
}
