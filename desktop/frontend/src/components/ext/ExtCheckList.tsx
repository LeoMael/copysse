import type { ReactNode } from "react";
import { cn } from "../../lib/cn";
import { Checkbox } from "../ui/checkbox";

export interface ExtCheckRow {
  id: string;
  name: string;
  description: string;
  size: string;
  badges: ReactNode;
  /** A la derecha, fuera de la casilla (p. ej., «Ver»). */
  action?: ReactNode;
  /** No se puede marcar: por qué. */
  disabled?: string;
}

interface Props {
  label: string;
  rows: ExtCheckRow[];
  selected: string[];
  onChange: (ids: string[]) => void;
}

/** Casillas de skills con «Marcar todas» las que se ven (lo marcado que no se ve no se toca). */
export function ExtCheckList({ label, rows, selected, onChange }: Props) {
  const ids = rows.filter((r) => !r.disabled).map((r) => r.id);
  const on = ids.filter((id) => selected.includes(id)).length;
  const all = on > 0 && on === ids.length;
  const toggleAll = () => onChange(all ? selected.filter((id) => !ids.includes(id)) : [...selected, ...ids.filter((id) => !selected.includes(id))]);
  const toggle = (id: string) => onChange(selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id]);
  return (
    <div className="overflow-hidden rounded-lg border border-border bg-surface">
      <label className="flex h-10 items-center gap-3 border-b border-border bg-surface-muted/60 px-4 text-[13px] font-medium">
        <Checkbox checked={all || (on > 0 && "indeterminate")} disabled={ids.length === 0} onCheckedChange={toggleAll} /> Marcar todas ({ids.length})
      </label>
      <ul aria-label={label} className="max-h-[max(220px,calc(100vh-460px))] divide-y divide-border overflow-y-auto">
        {rows.map((r) => (
          <li key={r.id} className={cn("flex items-center gap-2 pr-3", selected.includes(r.id) && "bg-primary-soft/40")}>
            <label className="flex min-w-0 flex-1 items-start gap-3 px-4 py-2.5">
              <Checkbox className="mt-0.5" aria-label={r.name} checked={selected.includes(r.id)} disabled={Boolean(r.disabled)} onCheckedChange={() => toggle(r.id)} />
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="flex flex-wrap items-center gap-1.5"><span className="text-sm font-medium break-all">{r.name}</span>{r.badges}</span>
                {(r.disabled || r.description) && <span className="line-clamp-2 text-xs text-muted-foreground">{r.disabled || r.description}</span>}
              </span>
              <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{r.size}</span>
            </label>
            {r.action}
          </li>
        ))}
      </ul>
    </div>
  );
}
