import type { HandoffEntry } from "../../bridge/handoffTypes";
import type { Navigate } from "../types";
import { HandoffCard } from "./HandoffCard";

/** Los trabajos que siguen en el servidor (Inicio y Servidor → Sesiones), cada uno con sus acciones. */
export function HandoffList({ items, onNavigate }: { items: HandoffEntry[]; onNavigate: Navigate }) {
  return (
    <ul className="grid gap-3 @3xl:grid-cols-2">
      {items.map((h) => (
        <li key={h.id}><HandoffCard entry={h} onBack={() => onNavigate({ screen: "server", tab: "sessions", handoff: h.id })} /></li>
      ))}
    </ul>
  );
}
