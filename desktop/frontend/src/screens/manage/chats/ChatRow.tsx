import { ArrowDownToLine, Eye, MoreHorizontal, Play, Trash2 } from "lucide-react";
import type { ReactNode } from "react";
import type { LocalChat } from "../../../bridge/chatTypes";
import { AccountName } from "../../../components/account/AccountName";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { Checkbox } from "../../../components/ui/checkbox";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "../../../components/ui/dropdown-menu";
import type { AccountNamed } from "../../../lib/accounts";
import { cn } from "../../../lib/cn";
import { formatDate, formatRelative, sessionTitle } from "../../../lib/format";
import type { Act, SendOptions } from "./chatActions";
import { canTrash, mark, messagesText, sizeText, whyNoTrash } from "./chatRows";
import { chatStatus } from "./chatStatus";
import { SendMenu } from "./SendMenu";

/** Alto fijo de cada fila, en rem (lo usa la virtualización). */
export const ROW_REM = 4;

/** Con sitio (lista de ≥ 80 rem), cada dato en su columna; las de la derecha miden siempre lo mismo. */
export const COLUMNS = {
  main: "@min-[80rem]/list:grid @min-[80rem]/list:grid-cols-[auto_auto_minmax(0,2.2fr)_minmax(0,1.3fr)_minmax(0,1fr)_7rem_7.5rem]",
  status: "@min-[80rem]/list:w-34 @min-[80rem]/list:shrink-0",
  actions: "@min-[80rem]/list:w-[14.5rem] @min-[80rem]/list:justify-end",
};


interface Props {
  chat: LocalChat;
  toolName: string;
  /** La cuenta, si su herramienta tiene varias (null = no hace falta decirla). */
  account: AccountNamed | null;
  send: SendOptions;
  handoff: boolean;
  checked: boolean;
  busy: boolean;
  /** Su detalle está abierto. */
  current: boolean;
  /** Alto en px. */
  height: number;
  /** Su sitio en la lista entera (solo se pintan las visibles). */
  index: number;
  total: number;
  onToggle: () => void;
  act: Act;
}

function Menu({ chat: c, title, busy, act }: Pick<Props, "chat" | "busy" | "act"> & { title: string }) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" disabled={busy} aria-label={`Más acciones para «${title}»`}><MoreHorizontal aria-hidden="true" /></Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        <DropdownMenuItem disabled={!c.resume} onSelect={() => act("continue", c)}>
          <Play aria-hidden="true" />{c.state === "open" ? "Continuar (ya está abierta)" : "Continuar…"}
        </DropdownMenuItem>
        {c.handoff?.server && <DropdownMenuItem onSelect={() => act("back", c)}><ArrowDownToLine aria-hidden="true" />Traer el trabajo de vuelta…</DropdownMenuItem>}
        <DropdownMenuSeparator />
        <DropdownMenuItem tone="danger" disabled={!canTrash(c)} onSelect={() => act("remove", c)}><Trash2 aria-hidden="true" />Borrar…</DropdownMenuItem>
        {!canTrash(c) && <p className="max-w-60 px-2 pb-1 text-xs text-muted-foreground">{whyNoTrash(c)}</p>}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

/** Un dato: en fila, separado por «·»; con columnas, en la suya (aunque esté vacía). */
function Cell({ first, children }: { first?: boolean; children?: ReactNode }) {
  return (
    <>
      {children && !first && <span aria-hidden="true" className="@min-[80rem]/list:hidden"> · </span>}
      <span className="@min-[80rem]/list:block @min-[80rem]/list:truncate @min-[80rem]/list:text-[0.8125rem]">{children}</span>
    </>
  );
}

const LINE = "@min-[80rem]/list:block @min-[80rem]/list:truncate";

function Meta({ chat: c, toolName, account }: Pick<Props, "chat" | "toolName" | "account">) {
  const dot = <span aria-hidden="true" className="@min-[80rem]/list:hidden"> · </span>;
  const messages = messagesText(c);
  return (
    <span className="truncate text-xs text-muted-foreground @min-[80rem]/list:contents" title={`${c.cwd}\nÚltimo uso: ${formatDate(c.lastUsed)}`}>
      <span className="sm:hidden">{chatStatus(c).label} · </span>
      <Cell first><span className={LINE}>{toolName}</span>{account && <>{dot}<AccountName account={account} className="@min-[80rem]/list:block @min-[80rem]/list:text-xs" /></>}</Cell>
      <Cell>{c.project}</Cell>
      <Cell>{mark(c, "last_used", formatRelative(c.lastUsed))}</Cell>
      <Cell>{(messages || c.archived) && <><span className={LINE}>{messages}</span>{c.archived && <>{messages && dot}<span className={cn(LINE, "@min-[80rem]/list:text-xs")}>archivada</span></>}</>}</Cell>
    </span>
  );
}

/** Una conversación: qué es, dónde y cuándo, su estado, lo que ocupa y sus acciones. Lo que lleva ≈ es aproximado. */
export function ChatRow({ chat: c, toolName, account, send, handoff, checked, busy, current, height, index, total, onToggle, act }: Props) {
  const title = sessionTitle(c.title);
  const status = chatStatus(c);
  return (
    <li style={{ height }} aria-posinset={index + 1} aria-setsize={total} aria-current={current || undefined}
      className={cn("flex items-center gap-3 border-b border-border px-4 transition-colors last:border-b-0 hover:bg-surface-muted/60 max-sm:gap-2 max-sm:px-2.5",
        checked && "bg-primary-soft/40 hover:bg-primary-soft/60", current && "bg-surface-muted shadow-[inset_3px_0_0_var(--primary)]")}>
      <label className={cn("flex h-full min-w-0 flex-1 cursor-pointer items-center gap-3 max-sm:gap-2", COLUMNS.main)}>
        <Checkbox checked={checked} onCheckedChange={onToggle} aria-label={`Marcar «${title}»`} />
        <ToolIcon tool={c.tool} name={toolName} size="sm" className="max-sm:hidden" />
        <span className="flex min-w-0 flex-1 flex-col @min-[80rem]/list:contents">
          <span className="truncate text-sm font-medium" title={title}>{title}</span>
          <Meta chat={c} toolName={toolName} account={account} />
        </span>
      </label>
      <span className={cn("flex min-w-0 max-sm:hidden", COLUMNS.status)}><Badge tone={status.tone} className="max-w-44 overflow-hidden"><span className="truncate" title={status.label}>{status.label}</span></Badge></span>
      <span className="w-18 shrink-0 text-right text-xs tabular-nums text-muted-foreground max-sm:hidden">{sizeText(c)}</span>
      <span className={cn("flex shrink-0 items-center gap-1.5", COLUMNS.actions)}>
        <Button size="sm" onClick={() => act("show", c)} aria-label={`Ver «${title}»`}><Eye aria-hidden="true" /> <span className="max-sm:sr-only">Ver</span></Button>
        <SendMenu label={`Enviar «${title}»`} onServer={send.toServer ? () => act("toServer", c) : undefined}
          onFile={send.toFile ? () => act("toFile", c) : undefined} onHandoff={handoff ? () => act("handoff", c) : undefined} />
        <Menu chat={c} title={title} busy={busy} act={act} />
      </span>
    </li>
  );
}
