import { Checkbox } from "../../components/ui/checkbox";
import { totalSize } from "./chatsForm";
import type { Session } from "../../bridge/types";
import { conversationsText } from "../../lib/format";

interface Props {
  visible: Session[];
  /** Marcadas todas las que se ven (true), ninguna (false) o solo algunas ("indeterminate"). */
  state: boolean | "indeterminate";
  onToggle: () => void;
}

/** Cabecera de la lista: «Marcar todas (N)» las que se ven (a medias si solo hay algunas) y, a la derecha, cuántas son y cuánto ocupan. */
export function SelectAllBar({ visible, state, onToggle }: Props) {
  return (
    <div className="flex h-10 items-center gap-3 border-b border-border bg-surface-muted/60 px-4">
      <label className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-[0.8125rem] font-medium">
        <Checkbox checked={state} onCheckedChange={onToggle} />
        Marcar todas ({visible.length})
      </label>
      <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{conversationsText(visible.length)} · {totalSize(visible)}</span>
    </div>
  );
}
