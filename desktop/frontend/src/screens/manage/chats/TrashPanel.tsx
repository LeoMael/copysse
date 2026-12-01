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
import { TRASH_RULE, trashExpiry } from "../../../lib/trash";

interface Props {
  trash: Query<ChatTrash>;
  busy: boolean;
  onRestore: (ids: string[]) => void;
  /** Lo que se pueda de las que están incompletas o chocan. */
  onRecover: (ids: string[]) => void;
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
        <span className="text-xs text-muted-foreground">{[toolName, e.project, formatSize(e.size), `borrada ${formatRelative(e.trashedAt)}`, trashExpiry(e)].filter(Boolean).join(" · ")}</span>
        {e.problem && <span className="break-words text-xs text-warning">{e.problem}</span>}
      </span>
      <Button size="sm" disabled={busy} onClick={onRestore} aria-label={`${e.problem ? "Recuperar" : "Restaurar"} «${title}»`}><ArchiveRestore aria-hidden="true" /> {e.problem ? "Recuperar" : "Restaurar"}</Button>
    </li>
  );
}

/** La papelera de conversaciones (30 días): restaurar o vaciar (de peligro, lo confirma el backend). */
export function TrashPanel({ trash, busy, onRestore, onRecover, onEmpty, onBack }: Props) {
  const tools = useTools().data;
  const entries = trash.data?.entries ?? [];
  const whole = entries.filter((e) => !e.problem);
  const broken = trash.data?.broken ?? 0;
  const bar = trash.data ? `${conversationsText(entries.length)} en la papelera · ${formatSize(trash.data.size)}. ${TRASH_RULE}` : TRASH_RULE;
  return (
    <section aria-label="Papelera" className="flex flex-col gap-4 fill:min-h-0 fill:flex-1">
      <div><Button size="sm" variant="ghost" autoFocus onClick={onBack}><ArrowLeft aria-hidden="true" /> Volver a las conversaciones</Button></div>
      <PanelBar text={bar}>
        {entries.length > 0 && <Button disabled={busy || whole.length === 0} onClick={() => onRestore(whole.map((e) => e.id))}><ArchiveRestore aria-hidden="true" /> Restaurar todas</Button>}
        {entries.length + broken > 0 && <Button className="text-danger" disabled={busy} onClick={onEmpty}><Trash2 aria-hidden="true" /> Vaciar la papelera…</Button>}
      </PanelBar>
      <ErrorNote message={trash.error} todo="vuelve a las conversaciones y ábrela otra vez." />
      {trash.loading && <div role="status" aria-label="Mirando la papelera…"><Skeleton className="h-24" /></div>}
      {trash.data && <LineList lines={trash.data.warnings} label="Avisos" />}
      {trash.data && entries.length + broken === 0 && <EmptyState icon={<Trash2 />} title="La papelera está vacía.">Lo que borres pasa aquí y se puede restaurar durante 30 días.</EmptyState>}
      {entries.length > 0 && (
        <Card className="relative fill:min-h-24 fill:overflow-y-auto"><ul aria-label="En la papelera" className="divide-y divide-border">
          {entries.map((e) => <Entry key={e.id} entry={e} toolName={toolNameIn(tools, e.tool)} busy={busy} onRestore={() => (e.problem ? onRecover : onRestore)([e.id])} />)}
        </ul></Card>
      )}
    </section>
  );
}
