import { ArrowUpFromLine } from "lucide-react";
import type { HubChat } from "../../../bridge/serverTypes";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { formatSize, sessionTitle } from "../../../lib/format";
import { statusTone } from "../../../lib/hubChats";

interface Props {
  chat: HubChat;
  toolName: string;
  onPush: () => void;
  disabled: boolean;
}

/** Una conversación que solo está en este equipo: título, proyecto, tamaño y «Subir». */
export function LocalChatRow({ chat: c, toolName, onPush, disabled }: Props) {
  const title = sessionTitle(c.title);
  const meta = [c.project && `proyecto ${c.project}`, formatSize(c.size)].filter(Boolean).join(" · ");
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <ToolIcon tool={c.tool} name={toolName} size="sm" />
      <span className="flex min-w-40 flex-1 flex-col">
        <span className="truncate text-sm font-medium">{title}</span>
        <span className="truncate text-xs text-muted-foreground"><span className="sr-only">{toolName} · </span>{meta}</span>
      </span>
      <Badge tone={statusTone(c.status)}>{c.statusLabel}</Badge>
      <Button size="sm" disabled={disabled} onClick={onPush} aria-label={`Subir «${title}»`}><ArrowUpFromLine aria-hidden="true" /> Subir</Button>
    </li>
  );
}
