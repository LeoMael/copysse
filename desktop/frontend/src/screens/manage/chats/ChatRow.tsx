import { ArrowDownToLine, Eye, MoreHorizontal, Play, Trash2 } from "lucide-react";
import type { LocalChat } from "../../../bridge/chatTypes";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { Checkbox } from "../../../components/ui/checkbox";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "../../../components/ui/dropdown-menu";
import { cn } from "../../../lib/cn";
import { formatDate, formatRelative, sessionTitle } from "../../../lib/format";
import type { Act, SendOptions } from "./chatActions";
import { canTrash, mark, messagesText, sizeText, whyNoTrash } from "./chatRows";
import { chatStatus } from "./chatStatus";
import { SendMenu } from "./SendMenu";

/** Alto fijo de cada fila (lo usa la virtualización). */
export const ROW_HEIGHT = 64;

interface Props {
  chat: LocalChat;
  toolName: string;
  /** La cuenta, si su herramienta tiene varias ("" = no hace falta decirla). */
  account: string;
  send: SendOptions;
  handoff: boolean;
  checked: boolean;
  busy: boolean;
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

/** Una conversación: qué es, dónde y cuándo, su estado, lo que ocupa y sus acciones. Lo que lleva ≈ es aproximado. */
export function ChatRow({ chat: c, toolName, account, send, handoff, checked, busy, index, total, onToggle, act }: Props) {
  const title = sessionTitle(c.title);
  const status = chatStatus(c);
  const meta = [toolName, account, c.project, mark(c, "last_used", formatRelative(c.lastUsed)), messagesText(c), c.archived && "archivada"].filter(Boolean).join(" · ");
  return (
    <li style={{ height: ROW_HEIGHT }} aria-posinset={index + 1} aria-setsize={total}
      className={cn("flex items-center gap-3 border-b border-border px-4 transition-colors last:border-b-0 hover:bg-surface-muted/60 max-sm:gap-2 max-sm:px-2.5", checked && "bg-primary-soft/40 hover:bg-primary-soft/60")}>
      <label className="flex h-full min-w-0 flex-1 cursor-pointer items-center gap-3 max-sm:gap-2">
        <Checkbox checked={checked} onCheckedChange={onToggle} aria-label={`Marcar «${title}»`} />
        <ToolIcon tool={c.tool} name={toolName} size="sm" className="max-sm:hidden" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium" title={title}>{title}</span>
          <span className="truncate text-xs text-muted-foreground" title={`${c.cwd}\nÚltimo uso: ${formatDate(c.lastUsed)}`}><span className="sm:hidden">{status.label} · </span>{meta}</span>
        </span>
      </label>
      <Badge tone={status.tone} className="max-w-44 overflow-hidden max-sm:hidden"><span className="truncate" title={status.label}>{status.label}</span></Badge>
      <span className="w-18 shrink-0 text-right text-xs tabular-nums text-muted-foreground max-sm:hidden">{sizeText(c)}</span>
      <span className="flex shrink-0 items-center gap-1.5">
        <Button size="sm" onClick={() => act("show", c)} aria-label={`Ver «${title}»`}><Eye aria-hidden="true" /> <span className="max-sm:sr-only">Ver</span></Button>
        <SendMenu label={`Enviar «${title}»`} onServer={send.toServer ? () => act("toServer", c) : undefined}
          onFile={send.toFile ? () => act("toFile", c) : undefined} onHandoff={handoff ? () => act("handoff", c) : undefined} />
        <Menu chat={c} title={title} busy={busy} act={act} />
      </span>
    </li>
  );
}
