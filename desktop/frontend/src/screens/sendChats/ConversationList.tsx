import type { Session } from "../../bridge/types";
import { useRowWindow } from "../../hooks/useRowWindow";
import type { Selection } from "../../hooks/useSelection";
import { toggleVisible, visibleState } from "./chatsForm";
import { ConversationRow, ROW_REM } from "./ConversationRow";
import { SelectAllBar } from "./SelectAllBar";

/**
 * Conversaciones con título legible, fecha relativa, tamaño y "abierta ahora"; se pueden marcar varias.
 * Con muchas (≥ 200) solo se pintan las visibles.
 */
export function ConversationList({ items, selection }: { items: Session[]; selection: Selection }) {
  const { attach, ...win } = useRowWindow(items.length, ROW_REM, 400);
  const ids = items.map((s) => s.id);
  return (
    <div className="overflow-hidden rounded-lg border border-border bg-surface">
      <SelectAllBar visible={items} state={visibleState(selection.ids, ids)} onToggle={() => selection.set(toggleVisible(selection.ids, ids))} />
      <div ref={attach} className="max-h-[max(14rem,50cqh)] overflow-y-auto" onScroll={win.onScroll} data-testid="convo-scroll">
        <ul aria-label="Conversaciones" style={{ paddingTop: win.padTop, paddingBottom: win.padBottom }}>
          {items.slice(win.start, win.end).map((s) => (
            <ConversationRow key={s.id} s={s} height={win.rowHeight} checked={selection.has(s.id)} onToggle={() => selection.toggle(s.id)} />
          ))}
        </ul>
      </div>
    </div>
  );
}
