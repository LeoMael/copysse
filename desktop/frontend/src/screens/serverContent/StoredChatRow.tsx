import { ArrowDownToLine, History, Trash2 } from "lucide-react";
import type { StoredChat } from "../../bridge/contentTypes";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { formatDate, formatRelative, formatSize, sessionTitle } from "../../lib/format";
import { canPull, statusTone } from "../../lib/hubChats";
import { memberText, versionsText } from "../../lib/stored";

interface Props {
  chat: StoredChat;
  toolName: string;
  busy: boolean;
  onPull: () => void;
  onRemove: () => void;
  onVersions: () => void;
}

/** Qué es y cuánto ocupa; cuándo, quién y desde qué equipo se subió. */
function Meta({ chat: c, toolName }: Pick<Props, "chat" | "toolName">) {
  const what = [toolName, c.project && `proyecto ${c.project}`, versionsText(c), formatSize(c.storedSize)].filter(Boolean).join(" · ");
  const extra = [c.author !== c.by && `la creó ${memberText(c.author)}`, c.parent && "es una rama de otra conversación", c.note].filter(Boolean);
  return (
    <>
      <span className="text-xs text-muted-foreground">{what}</span>
      <span className="text-xs text-muted-foreground">
        Subida {formatRelative(c.pushedAt)} (<time dateTime={c.pushedAt}>{formatDate(c.pushedAt)}</time>) por {memberText(c.by)}
        {extra.length > 0 && ` · ${extra.join(" · ")}`}
      </span>
    </>
  );
}

/** Una conversación guardada en el servidor, su estado frente a este equipo y sus acciones (borrar es solo del servidor). */
export function StoredChatRow({ chat: c, toolName, busy, onPull, onRemove, onVersions }: Props) {
  const title = sessionTitle(c.title);
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <ToolIcon tool={c.tool} name={toolName} size="sm" />
      <span className="flex min-w-60 flex-1 flex-col">
        <span className="truncate text-sm font-medium">{title}</span>
        <Meta chat={c} toolName={toolName} />
      </span>
      <Badge tone={statusTone(c.status)}>{c.statusLabel}</Badge>
      <span className="flex flex-wrap gap-1.5">
        {canPull(c) && <Button size="sm" disabled={busy || c.note !== ""} onClick={onPull} aria-label={`Traer «${title}»`}><ArrowDownToLine aria-hidden="true" /> Traer</Button>}
        <Button size="sm" variant="ghost" onClick={onVersions} aria-label={`Ver versiones de «${title}»`}><History aria-hidden="true" /> Versiones</Button>
        <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy} onClick={onRemove}
          aria-label={`Borrar del servidor «${title}»`}><Trash2 aria-hidden="true" /> Borrar del servidor…</Button>
      </span>
    </li>
  );
}
