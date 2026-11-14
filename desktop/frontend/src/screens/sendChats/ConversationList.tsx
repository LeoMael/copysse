import { MessagesSquare } from "lucide-react";
import type { Session } from "../../bridge/types";
import { EmptyState } from "../../components/EmptyState";
import { Badge } from "../../components/ui/badge";
import { Checkbox } from "../../components/ui/checkbox";
import { useRowWindow } from "../../hooks/useRowWindow";
import type { Selection } from "../../hooks/useSelection";
import { cn } from "../../lib/cn";
import { baseName, formatRelative, formatSize } from "../../lib/format";

const ROW = 56;

function Row({ s, checked, onToggle }: { s: Session; checked: boolean; onToggle: () => void }) {
  return (
    <li style={{ height: ROW }} className="border-b border-border last:border-b-0">
      <label className={cn("flex h-full cursor-pointer items-center gap-3 px-4 transition-colors hover:bg-surface-muted/60", checked && "bg-primary-soft/40")}>
        <Checkbox checked={checked} onCheckedChange={onToggle} />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="flex items-center gap-2 text-sm font-medium">
            <span className="truncate">{s.title || "(sin título)"}</span>
            {s.running && <Badge tone="warn">abierta ahora</Badge>}
          </span>
          <span className="truncate text-xs text-muted-foreground">{formatRelative(s.modTime)} · {formatSize(s.size)} · {baseName(s.cwd)}</span>
        </span>
      </label>
    </li>
  );
}

/**
 * Conversaciones con título legible, fecha relativa, tamaño y "abierta ahora"; se pueden marcar varias.
 * Con muchas (≥ 200) solo se pintan las visibles.
 */
export function ConversationList({ items, selection }: { items: Session[]; selection: Selection }) {
  const win = useRowWindow(items.length, ROW, 400);
  if (items.length === 0) {
    return <EmptyState icon={<MessagesSquare />} title="No hay conversaciones aquí.">Prueba con otro proyecto, otra búsqueda u otra cuenta.</EmptyState>;
  }
  const all = items.every((s) => selection.has(s.id));
  return (
    <div className="overflow-hidden rounded-lg border border-border">
      <label className="flex h-10 items-center gap-3 border-b border-border bg-surface-muted/60 px-4 text-[13px] font-medium">
        <Checkbox checked={all} onCheckedChange={() => selection.set(all ? [] : items.map((s) => s.id))} />
        Marcar todas ({items.length})
      </label>
      <div className="max-h-[400px] overflow-y-auto" onScroll={win.onScroll} data-testid="convo-scroll">
        <ul aria-label="Conversaciones" style={{ paddingTop: win.padTop, paddingBottom: win.padBottom }}>
          {items.slice(win.start, win.end).map((s) => (
            <Row key={s.id} s={s} checked={selection.has(s.id)} onToggle={() => selection.toggle(s.id)} />
          ))}
        </ul>
      </div>
    </div>
  );
}
