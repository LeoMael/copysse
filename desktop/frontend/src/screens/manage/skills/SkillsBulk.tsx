import { Copy, Send, Trash2 } from "lucide-react";
import type { ExtItem } from "../../../bridge/extTypes";
import { whyNotCopyable, whyNotRemovable } from "../../../components/ext/extView";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import { countText, formatSize } from "../../../lib/format";

interface Props {
  chosen: ExtItem[];
  clashes: Set<string>;
  onClear: () => void;
  onCopy: (list: ExtItem[]) => void;
  onSend: (list: ExtItem[]) => void;
  onRemove: (list: ExtItem[]) => void;
}

/** Lo que se puede hacer con las marcadas; cada botón dice con cuántas (las que no pueden se quedan fuera). */
export function SkillsBulk({ chosen, clashes, onClear, onCopy, onSend, onRemove }: Props) {
  const copyable = chosen.filter((x) => !whyNotCopyable(x, clashes));
  const removable = chosen.filter((x) => !whyNotRemovable(x));
  const size = chosen.reduce((n, x) => n + x.size, 0);
  return (
    <ActionBar label="Con las marcadas" hint={`${countText(chosen.length, "marcada", "marcadas")} · ${formatSize(size)}`}>
      <Button variant="ghost" onClick={onClear}>Desmarcar</Button>
      <Button disabled={copyable.length === 0} onClick={() => onCopy(copyable)}><Copy aria-hidden="true" /> Copiar {copyable.length} a…</Button>
      <Button disabled={copyable.length === 0} onClick={() => onSend(copyable)}><Send aria-hidden="true" /> Enviar {copyable.length}</Button>
      <Button variant="danger" disabled={removable.length === 0} onClick={() => onRemove(removable)}><Trash2 aria-hidden="true" /> Borrar {removable.length}…</Button>
    </ActionBar>
  );
}
