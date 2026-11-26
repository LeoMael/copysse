import { useHandoffs } from "../../hooks/handoffQueries";
import type { Navigate } from "../types";
import { HandoffCard } from "./HandoffCard";

/**
 * «En el servidor» en Inicio: los trabajos que siguen en tu servidor (handoff status), cada uno con «Traer de vuelta».
 * Sin ninguno no se enseña nada; si no se pudo mirar, lo dice en una línea.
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
      <h2 className="text-[13px] font-semibold text-muted-foreground">En el servidor</h2>
      <ul className="grid gap-3 @3xl:grid-cols-2">
        {items.map((h) => (
          <li key={h.id}><HandoffCard entry={h} onBack={() => onNavigate({ screen: "handoff", handoff: h.id })} /></li>
        ))}
      </ul>
    </section>
  );
}
