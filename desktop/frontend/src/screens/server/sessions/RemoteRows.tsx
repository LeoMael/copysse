import { Eye, Square, Trash2 } from "lucide-react";
import type { ReactNode } from "react";
import type { RemoteChat, RemoteProc } from "../../../bridge/sessionTypes";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { accountNameText } from "../../../lib/accounts";
import { countText, formatRelative, formatSize, sessionTitle } from "../../../lib/format";
import { toolName } from "../../../lib/tools";
import { procLine } from "./sessionText";

const DANGER = "text-danger hover:bg-danger-soft";

function Row({ tool, title, meta, badge, children }: { tool: string; title: string; meta: string; badge: ReactNode; children: ReactNode }) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <ToolIcon tool={tool} size="sm" />
      <span className="flex min-w-52 flex-1 flex-col">
        <span className="truncate text-sm font-medium" title={title}>{title}</span>
        <span className="truncate text-xs text-muted-foreground" title={meta}>{meta}</span>
      </span>
      {badge}
      <span className="ml-auto flex flex-wrap justify-end gap-1.5">{children}</span>
    </li>
  );
}

interface ChatProps {
  chat: RemoteChat;
  busy: boolean;
  onShow: () => void;
  onStop: () => void;
  onRemove: () => void;
}

/** Una conversación que está en el servidor sin ser de ningún traspaso. */
export function RemoteChatRow({ chat: c, busy, onShow, onStop, onRemove }: ChatProps) {
  const title = sessionTitle(c.title);
  const open = c.state === "open";
  const meta = [toolName(c.tool), c.account !== "default" && accountNameText(c.account), c.project, c.open?.started ? `abierta ${formatRelative(c.open.started)}` : c.lastUsed && formatRelative(c.lastUsed),
    c.messages > 0 && countText(c.messages, "mensaje", "mensajes"), formatSize(c.size)].filter(Boolean).join(" · ");
  return (
    <Row tool={c.tool} title={title} meta={meta} badge={open ? <Badge tone="warn">Abierta sin copysse</Badge> : <Badge>Cerrada</Badge>}>
      <Button size="sm" onClick={onShow} aria-label={`Ver «${title}»`}><Eye aria-hidden="true" /> Ver</Button>
      {open
        ? <Button size="sm" variant="ghost" className={DANGER} disabled={busy} onClick={onStop} aria-label={`Parar «${title}»`}><Square aria-hidden="true" /> Parar…</Button>
        : <Button size="sm" variant="ghost" className={DANGER} disabled={busy} onClick={onRemove} aria-label={`Borrar «${title}» del servidor`}><Trash2 aria-hidden="true" /> Borrar…</Button>}
    </Row>
  );
}

/** Un agente abierto en el servidor que no arrancó copysse y cuya conversación no se sabe. */
export function RemoteProcRow({ proc: p, busy, onStop }: { proc: RemoteProc; busy: boolean; onStop: () => void }) {
  const name = toolName(p.tool);
  return (
    <Row tool={p.tool} title={`${name} sin copysse`} meta={procLine(p)} badge={<Badge tone="warn">En marcha</Badge>}>
      {p.ref
        ? <Button size="sm" variant="ghost" className={DANGER} disabled={busy} onClick={onStop} aria-label={`Parar ${name} (proceso ${p.pid})`}><Square aria-hidden="true" /> Parar…</Button>
        : <span className="text-xs text-muted-foreground">No se puede parar desde aquí.</span>}
    </Row>
  );
}
