import type { Session } from "../../bridge/types";
import { EmptyState } from "../../components/EmptyState";
import type { Selection } from "../../hooks/useSelection";
import { baseName, formatRelative, formatSize } from "../../lib/format";

interface Props {
  items: Session[];
  selection: Selection;
}

/** Conversaciones con título legible, fecha relativa, tamaño y "abierta ahora". Se pueden marcar varias. */
export function ConversationList({ items, selection }: Props) {
  if (items.length === 0) {
    return <EmptyState title="No hay conversaciones aquí.">Prueba con «Todos los proyectos» o con otra cuenta (Atrás).</EmptyState>;
  }
  const all = items.every((s) => selection.has(s.id));
  return (
    <div className="stack">
      <label className="check">
        <input type="checkbox" checked={all} onChange={() => selection.set(all ? [] : items.map((s) => s.id))} />
        Marcar todas ({items.length})
      </label>
      <ul className="convos" aria-label="Conversaciones">
        {items.map((s) => (
          <li key={s.id}>
            <label className={`convo${selection.has(s.id) ? " convo-checked" : ""}`}>
              <input type="checkbox" checked={selection.has(s.id)} onChange={() => selection.toggle(s.id)} />
              <span className="convo-body">
                <span className="convo-title">
                  {s.title || "(sin título)"} {s.running && <span className="badge badge-warn">abierta ahora</span>}
                </span>
                <span className="convo-meta">{formatRelative(s.modTime)} · {formatSize(s.size)} · {baseName(s.cwd)}</span>
              </span>
            </label>
          </li>
        ))}
      </ul>
    </div>
  );
}
