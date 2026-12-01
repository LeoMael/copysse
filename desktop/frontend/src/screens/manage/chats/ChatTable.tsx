import { useMemo } from "react";
import type { LocalChat } from "../../../bridge/chatTypes";
import type { Account, Tool } from "../../../bridge/types";
import { Checkbox } from "../../../components/ui/checkbox";
import { useAllAccounts, useTools } from "../../../hooks/queries";
import { defaultServer, useServers } from "../../../hooks/serverQueries";
import { useRowWindow } from "../../../hooks/useRowWindow";
import { cn } from "../../../lib/cn";
import { conversationsText } from "../../../lib/format";
import { toolNameIn } from "../../../lib/tools";
import { VIRTUALIZE_FROM } from "../../../lib/windowing";
import { canHandoff, sendOptions, type Act } from "./chatActions";
import { accountName, chatKey, totalSize } from "./chatRows";
import { ChatRow, COLUMNS, ROW_REM } from "./ChatRow";

interface Props {
  /** Las que se ven, ya ordenadas. */
  chats: LocalChat[];
  selected: ReadonlySet<string>;
  onSelect: (keys: string[]) => void;
  busy: boolean;
  /** La que se ve al lado ("" = ninguna). */
  current: string;
  act: Act;
}

/** Las herramientas con más de una cuenta: solo entonces se dice cuál. */
function manyAccounts(accounts: Account[] | undefined): Set<string> {
  const seen = new Set<string>();
  return new Set((accounts ?? []).filter((a) => seen.has(a.tool) || !seen.add(a.tool)).map((a) => a.tool));
}

/** El nombre de una columna (cada fila ya dice qué es cada dato). */
function Name({ className, children }: { className?: string; children: string }) {
  return <span aria-hidden="true" className={cn("hidden text-xs font-medium text-muted-foreground @min-[80rem]/list:block", className)}>{children}</span>;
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
    <div className="sticky top-0 z-10 flex h-10 items-center gap-3 border-b border-border bg-surface-muted px-4 max-sm:px-2.5">
      <label className={cn("flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-[0.8125rem] font-medium", COLUMNS.main)}>
        <Checkbox checked={state} onCheckedChange={toggle} /> <span className="@min-[80rem]/list:col-span-2">Marcar todas ({chats.length})</span>
        {["Cuenta", "Proyecto", "Último uso", "Mensajes"].map((name) => <Name key={name}>{name}</Name>)}
      </label>
      <Name className={COLUMNS.status}>Estado</Name>
      <Name className="w-18 shrink-0 text-right">Tamaño</Name>
      <span className={cn("flex shrink-0 text-xs tabular-nums text-muted-foreground", COLUMNS.actions)}>{conversationsText(chats.length)} · {totalSize(chats)}</span>
    </div>
  );
}

interface RowData { tools: Tool[] | undefined; accounts: Account[] | undefined; many: Set<string> }

/** La lista, con su propio desplazamiento (la cabecera se queda): con muchas solo se pintan las visibles. */
export function ChatTable({ chats, selected, onSelect, busy, current, act }: Props) {
  const { attach, ...win } = useRowWindow(chats.length, ROW_REM, 900);
  const accounts = useAllAccounts().data;
  const tools = useTools().data;
  const server = defaultServer(useServers().data);
  const d: RowData = { tools, accounts, many: useMemo(() => manyAccounts(accounts), [accounts]) };
  const head = useMemo(() => <Head chats={chats} selected={selected} onSelect={onSelect} />, [chats, selected, onSelect]);
  const toggle = (k: string) => onSelect(selected.has(k) ? [...selected].filter((x) => x !== k) : [...selected, k]);
  return (
    <div ref={attach} onScroll={win.onScroll} data-testid="chats-scroll"
      className={cn("overflow-y-auto rounded-lg border border-border bg-surface shadow-xs fill:max-h-none relative fill:min-h-24",
        // En una ventana baja se desplaza la pantalla; solo si hay que virtualizar, también la lista.
        chats.length >= VIRTUALIZE_FROM && "max-h-[max(20rem,50cqh)]")}>
      {head}
      <ul aria-label="Conversaciones de este equipo" style={{ paddingTop: win.padTop, paddingBottom: win.padBottom }}>
        {chats.slice(win.start, win.end).map((c, i) => {
          const key = chatKey(c);
          return <ChatRow key={key} chat={c} toolName={toolNameIn(d.tools, c.tool)} account={d.many.has(c.tool) ? accountName(d.accounts, c) : ""}
            send={sendOptions(c.tool, d.tools, server !== undefined)} handoff={canHandoff(c, d.tools, server)} checked={selected.has(key)} busy={busy}
            current={key === current} height={win.rowHeight} index={win.start + i} total={chats.length} onToggle={() => toggle(key)} act={act} />;
        })}
      </ul>
    </div>
  );
}
