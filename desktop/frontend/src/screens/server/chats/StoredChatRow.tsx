import { ArrowDownToLine, ArrowUpFromLine, Eye, History, Play, Trash2 } from "lucide-react";
import type { StoredChat } from "../../../bridge/contentTypes";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { formatDate, formatRelative, formatSize, sessionTitle } from "../../../lib/format";
import { canPull, canPush, statusTone } from "../../../lib/hubChats";
import { memberText, versionsText } from "../../../lib/stored";

// En una lista estrecha (con el chat al lado), solo los iconos: el nombre lo dicen aria-label y title.
const TEXT = "@max-[60rem]/list:sr-only";

interface Props {
  chat: StoredChat;
  toolName: string;
  busy: boolean;
  /** No se puede subir (un grupo sin tu consentimiento). */
  pushDisabled?: boolean;
  onPull: () => void;
  /** Sin ellas, esa acción no se ofrece (Traer solo trae). */
  onPush?: () => void;
  onRemove?: () => void;
  /** En un grupo, la que no es de este equipo: se dice por qué no se ofrece borrarla. */
  locked?: boolean;
  onVersions?: () => void;
  /** Usarla en el servidor (solo las de un workspace). */
  onRun?: () => void;
  /** Leer el chat. */
  onShow?: () => void;
}

/** Qué es y cuánto ocupa; cuándo, quién y desde qué equipo se subió. */
function Meta({ chat: c, toolName, locked }: Pick<Props, "chat" | "toolName" | "locked">) {
  const what = [toolName, c.project && `proyecto ${c.project}`, versionsText(c), formatSize(c.storedSize)].filter(Boolean).join(" · ");
  const extra = [c.author !== c.by && `la creó ${memberText(c.author)}`, c.parent && "es una rama de otra conversación", c.note, locked && "no es de este equipo: no se puede borrar desde aquí"].filter(Boolean);
  return (
    <>
      <span className="text-xs text-muted-foreground">{what}</span>
      <span className="text-xs text-muted-foreground @min-[90rem]/list:col-start-2 @min-[90rem]/list:row-span-2 @min-[90rem]/list:row-start-1">
        Subida {formatRelative(c.pushedAt)} (<time dateTime={c.pushedAt}>{formatDate(c.pushedAt)}</time>) por {memberText(c.by)}
        {extra.length > 0 && ` · ${extra.join(" · ")}`}
      </span>
    </>
  );
}

/** Una conversación guardada en el servidor, su estado frente a este equipo y sus acciones (borrar es solo del servidor). */
export function StoredChatRow({ chat: c, toolName, busy, pushDisabled, onPush, onPull, onRemove, locked, onVersions, onRun, onShow }: Props) {
  const title = sessionTitle(c.title);
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <ToolIcon tool={c.tool} name={toolName} size="sm" />
      <span className="flex min-w-52 flex-1 flex-col @min-[90rem]/list:grid @min-[90rem]/list:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)] @min-[90rem]/list:items-center @min-[90rem]/list:gap-x-6">
        <span className="truncate text-sm font-medium">{title}</span>
        <Meta chat={c} toolName={toolName} locked={locked} />
      </span>
      <span className="flex min-w-0 @min-[90rem]/list:w-72"><Badge tone={statusTone(c.status)}>{c.statusLabel}</Badge></span>
      <span className="ml-auto flex flex-wrap justify-end gap-1.5 @min-[90rem]/list:w-[45rem]">
        {onPush && canPush(c) && <Button size="sm" disabled={busy || pushDisabled} onClick={onPush} aria-label={`Subir «${title}»`}><ArrowUpFromLine aria-hidden="true" /> Subir</Button>}
        {canPull(c) && <Button size="sm" disabled={busy || c.note !== ""} onClick={onPull} aria-label={`Traer «${title}»`}><ArrowDownToLine aria-hidden="true" /> Traer</Button>}
        {onShow && <Button size="sm" onClick={onShow} aria-label={`Ver «${title}»`}><Eye aria-hidden="true" /> Ver</Button>}
        {onRun && c.note === "" && <Button size="sm" variant="ghost" disabled={busy} onClick={onRun} title="Usar en el servidor" aria-label={`Usar en el servidor «${title}»`}><Play aria-hidden="true" /> <span className={TEXT}>Usar en el servidor</span></Button>}
        {onVersions && <Button size="sm" variant="ghost" onClick={onVersions} title="Versiones" aria-label={`Ver versiones de «${title}»`}><History aria-hidden="true" /> <span className={TEXT}>Versiones</span></Button>}
        {onRemove && <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy} onClick={onRemove}
          title="Borrar del servidor" aria-label={`Borrar del servidor «${title}»`}><Trash2 aria-hidden="true" /> <span className={TEXT}>Borrar del servidor…</span></Button>}
      </span>
    </li>
  );
}
