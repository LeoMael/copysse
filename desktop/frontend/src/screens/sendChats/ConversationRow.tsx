import type { Session } from "../../bridge/types";
import { Badge } from "../../components/ui/badge";
import { Checkbox } from "../../components/ui/checkbox";
import { cn } from "../../lib/cn";
import { baseName, formatRelative, formatSize, sessionTitle } from "../../lib/format";

/** Alto fijo de cada fila, en rem (lo usa la virtualización). */
export const ROW_REM = 3.5;

interface Props {
  s: Session;
  /** Alto en px. */
  height: number;
  checked: boolean;
  onToggle: () => void;
}

/** Una conversación: título legible, cuándo y en qué proyecto; a la derecha, «abierta ahora» y su tamaño. */
export function ConversationRow({ s, height, checked, onToggle }: Props) {
  return (
    <li style={{ height }} className="border-b border-border last:border-b-0">
      <label className={cn("flex h-full cursor-pointer items-center gap-3 px-4 transition-colors hover:bg-surface-muted/60", checked && "bg-primary-soft/40 hover:bg-primary-soft/60")}>
        <Checkbox checked={checked} onCheckedChange={onToggle} />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium">{sessionTitle(s.title)}</span>
          <span className="truncate text-xs text-muted-foreground">{formatRelative(s.modTime)} · {baseName(s.cwd)}</span>
        </span>
        {s.running && <Badge tone="warn" title="Está abierta en este momento: se lleva tal como está ahora.">abierta ahora</Badge>}
        <span className="w-16 shrink-0 text-right text-xs tabular-nums text-muted-foreground">{formatSize(s.size)}</span>
      </label>
    </li>
  );
}
