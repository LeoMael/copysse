import { ArrowDownToLine, ArrowUpFromLine } from "lucide-react";
import type { HubChat } from "../../bridge/serverTypes";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { formatSize, sessionTitle } from "../../lib/format";
import { canPull, canPush, statusTone } from "../../lib/hubChats";

interface Props {
  chat: HubChat;
  toolName: string;
  onPush: () => void;
  onPull: () => void;
  busy: boolean;
  pushDisabled: boolean;
}

/** Una conversación: título, proyecto, tamaño y quién la subió; su estado en palabras y «Subir» o «Traer» si toca. */
export function HubChatRow({ chat: c, toolName, onPush, onPull, busy, pushDisabled }: Props) {
  const title = sessionTitle(c.title);
  const meta = [c.project && `proyecto ${c.project}`, formatSize(c.size), c.by && `subida desde ${c.by}`].filter(Boolean).join(" · ");
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <ToolIcon tool={c.tool} name={toolName} size="sm" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium">{title}</span>
        <span className="truncate text-xs text-muted-foreground"><span className="sr-only">{toolName} · </span>{meta}</span>
      </span>
      <Badge tone={statusTone(c.status)}>{c.statusLabel}</Badge>
      <span className="flex gap-1.5">
        {canPush(c) && <Button size="sm" disabled={busy || pushDisabled} onClick={onPush} aria-label={`Subir «${title}»`}><ArrowUpFromLine aria-hidden="true" /> Subir</Button>}
        {canPull(c) && <Button size="sm" disabled={busy} onClick={onPull} aria-label={`Traer «${title}»`}><ArrowDownToLine aria-hidden="true" /> Traer</Button>}
      </span>
    </li>
  );
}
