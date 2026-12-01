import { ArchiveRestore, ArrowLeft, Trash2 } from "lucide-react";
import type { ChatTrash, TrashedChat } from "../../../bridge/chatTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { LineList } from "../../../components/LineList";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Skeleton } from "../../../components/ui/skeleton";
import { useTools } from "../../../hooks/queries";
import type { Query } from "../../../hooks/useQuery";
import { conversationsText, formatRelative, formatSize, sessionTitle } from "../../../lib/format";
import { toolNameIn } from "../../../lib/tools";

interface Props {
  trash: Query<ChatTrash>;
  busy: boolean;
  onRestore: (ids: string[]) => void;
  onEmpty: () => void;
  onBack: () => void;
}

function Entry({ entry: e, toolName, busy, onRestore }: { entry: TrashedChat; toolName: string; busy: boolean; onRestore: () => void }) {
  const title = sessionTitle(e.title);
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <ToolIcon tool={e.tool} name={toolName} size="sm" />
      <span className="flex min-w-48 flex-1 flex-col">
        <span className="truncate text-sm font-medium" title={title}>{title}</span>
        <span className="text-xs text-muted-foreground">{[toolName, e.project, formatSize(e.size), `borrada ${formatRelative(e.trashedAt)}`, `se pierde ${formatRelative(e.expiresAt)}`].filter(Boolean).join(" · ")}</span>
      </span>
      <Button size="sm" disabled={busy} onClick={onRestore} aria-label={`Restaurar «${title}»`}><ArchiveRestore aria-hidden="true" /> Restaurar</Button>
    </li>
  );
}

/** La papelera de conversaciones (30 días): restaurar o vaciar (de peligro, lo confirma el backend). */
export function TrashPanel({ trash, busy, onRestore, onEmpty, onBack }: Props) {
  const tools = useTools().data;
  const entries = trash.data?.entries ?? [];
  const bar = trash.data ? `${conversationsText(entries.length)} en la papelera · ${formatSize(trash.data.size)}. Cada una se guarda 30 días y después se borra sola.` : "Las que borraste en los últimos 30 días.";
  return (
    <section aria-label="Papelera" className="flex flex-col gap-4">
      <div><Button size="sm" variant="ghost" autoFocus onClick={onBack}><ArrowLeft aria-hidden="true" /> Volver a las conversaciones</Button></div>
      <PanelBar text={bar}>
        {entries.length > 0 && <>
          <Button disabled={busy} onClick={() => onRestore(entries.map((e) => e.id))}><ArchiveRestore aria-hidden="true" /> Restaurar todas</Button>
          <Button className="text-danger" disabled={busy} onClick={onEmpty}><Trash2 aria-hidden="true" /> Vaciar la papelera…</Button>
        </>}
      </PanelBar>
      <ErrorNote message={trash.error} todo="vuelve a las conversaciones y ábrela otra vez." />
      {trash.loading && <div role="status" aria-label="Mirando la papelera…"><Skeleton className="h-24" /></div>}
      {trash.data && <LineList lines={trash.data.warnings} label="Avisos" />}
      {trash.data && entries.length === 0 && <EmptyState icon={<Trash2 />} title="La papelera está vacía.">Lo que borres pasa aquí y se puede restaurar durante 30 días.</EmptyState>}
      {entries.length > 0 && (
        <Card><ul aria-label="En la papelera" className="max-h-[max(330px,calc(100vh-330px))] divide-y divide-border overflow-y-auto">
          {entries.map((e) => <Entry key={e.id} entry={e} toolName={toolNameIn(tools, e.tool)} busy={busy} onRestore={() => onRestore([e.id])} />)}
        </ul></Card>
      )}
    </section>
  );
}
