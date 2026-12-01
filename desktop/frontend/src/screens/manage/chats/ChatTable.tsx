import { useMemo } from "react";
import type { LocalChat } from "../../../bridge/chatTypes";
import type { Account, Tool } from "../../../bridge/types";
import { Checkbox } from "../../../components/ui/checkbox";
import { useAllAccounts, useTools } from "../../../hooks/queries";
import { defaultServer, useServers } from "../../../hooks/serverQueries";
import { useRowWindow } from "../../../hooks/useRowWindow";
import { conversationsText } from "../../../lib/format";
import { toolNameIn } from "../../../lib/tools";
import { canHandoff, sendOptions, type Act } from "./chatActions";
import { accountName, chatKey, totalSize } from "./chatRows";
import { ChatRow, ROW_HEIGHT } from "./ChatRow";

interface Props {
  /** Las que se ven, ya ordenadas. */
  chats: LocalChat[];
  selected: ReadonlySet<string>;
  onSelect: (keys: string[]) => void;
  busy: boolean;
  act: Act;
}

/** Las herramientas con más de una cuenta: solo entonces se dice cuál. */
function manyAccounts(accounts: Account[] | undefined): Set<string> {
  const seen = new Set<string>();
  return new Set((accounts ?? []).filter((a) => seen.has(a.tool) || !seen.add(a.tool)).map((a) => a.tool));
}

function Head({ chats, selected, onSelect }: Pick<Props, "chats" | "selected" | "onSelect">) {
  const keys = chats.map(chatKey);
  const on = keys.filter((k) => selected.has(k)).length;
  const state = on === 0 ? false : on === keys.length ? true : "indeterminate";
  const toggle = () => {
    const visible = new Set(keys);
    const others = [...selected].filter((k) => !visible.has(k));
    onSelect(state === true ? others : [...others, ...keys]);
  };
  return (
    <div className="flex h-10 items-center gap-3 border-b border-border bg-surface-muted/60 px-4 max-sm:px-2.5">
      <label className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-[13px] font-medium">
        <Checkbox checked={state} onCheckedChange={toggle} /> Marcar todas ({chats.length})
      </label>
      <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{conversationsText(chats.length)} · {totalSize(chats)}</span>
    </div>
  );
}

interface RowData { tools: Tool[] | undefined; accounts: Account[] | undefined; many: Set<string> }

/** La lista, con su propio desplazamiento: con muchas solo se pintan las visibles. */
export function ChatTable({ chats, selected, onSelect, busy, act }: Props) {
  const win = useRowWindow(chats.length, ROW_HEIGHT, 900);
  const accounts = useAllAccounts().data;
  const tools = useTools().data;
  const server = defaultServer(useServers().data);
  const d: RowData = { tools, accounts, many: useMemo(() => manyAccounts(accounts), [accounts]) };
  const head = useMemo(() => <Head chats={chats} selected={selected} onSelect={onSelect} />, [chats, selected, onSelect]);
  const toggle = (k: string) => onSelect(selected.has(k) ? [...selected].filter((x) => x !== k) : [...selected, k]);
  return (
    <div className="overflow-hidden rounded-lg border border-border bg-surface shadow-xs">
      {head}
      <div className="max-h-[max(330px,calc(100vh-390px))] overflow-y-auto" onScroll={win.onScroll} data-testid="chats-scroll">
        <ul aria-label="Conversaciones de este equipo" style={{ paddingTop: win.padTop, paddingBottom: win.padBottom }}>
          {chats.slice(win.start, win.end).map((c, i) => {
            const key = chatKey(c);
            return <ChatRow key={key} chat={c} toolName={toolNameIn(d.tools, c.tool)} account={d.many.has(c.tool) ? accountName(d.accounts, c) : ""}
              send={sendOptions(c.tool, d.tools, server !== undefined)} handoff={canHandoff(c, d.tools, server)} checked={selected.has(key)} busy={busy}
              index={win.start + i} total={chats.length} onToggle={() => toggle(key)} act={act} />;
          })}
        </ul>
      </div>
    </div>
  );
}
