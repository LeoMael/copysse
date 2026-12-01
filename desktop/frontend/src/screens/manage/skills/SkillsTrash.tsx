import { RotateCcw, Trash2 } from "lucide-react";
import type { ExtTrash } from "../../../bridge/extTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { ExtBadges } from "../../../components/ext/ExtBadges";
import { usePlaces } from "../../../components/ext/usePlaces";
import { LineList } from "../../../components/LineList";
import { OpDialog } from "../../../components/op/OpDialog";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Skeleton } from "../../../components/ui/skeleton";
import { useOperation } from "../../../hooks/useOperation";
import type { Query } from "../../../hooks/useQuery";
import { countText, formatRelative, formatSize } from "../../../lib/format";

/** La papelera de skills: 30 días para recuperarlas; vaciarla es para siempre (acción de peligro). */
export function SkillsTrash({ trash }: { trash: Query<ExtTrash> }) {
  const { place } = usePlaces();
  const op = useOperation();
  const busy = op.state.phase !== "idle";
  const t = trash.data;
  if (!t) return trash.error ? <ErrorNote message={trash.error} todo="pulsa «Volver a mirar»." /> : <div role="status" aria-label="Mirando la papelera…"><Skeleton className="h-40" /></div>;
  return (
    <>
      <LineList lines={t.warnings} label="Avisos" />
      {t.entries.length === 0 ? <EmptyState icon={<Trash2 />} title="La papelera está vacía.">Lo que borres se guarda aquí 30 días.</EmptyState> : (
        <Card>
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border px-4 py-2.5">
            <p className="text-[13px] text-muted-foreground">{countText(t.entries.length, "skill", "skills")} · {formatSize(t.size)}</p>
            <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy} onClick={() => void op.run((b) => b.StartExtTrashEmpty(0))}>Vaciar papelera…</Button>
          </div>
          <ul aria-label="Papelera de skills" className="divide-y divide-border">
            {t.entries.map((e) => (
              <li key={e.id} className="flex flex-wrap items-center gap-3 px-4 py-3">
                <ToolIcon tool={e.tool} size="sm" />
                <span className="flex min-w-52 flex-1 flex-col gap-0.5">
                  <span className="flex flex-wrap items-center gap-1.5"><span className="text-sm font-medium break-all">{e.name}</span><ExtBadges kind={e.kind} runsCode={false} secrets={false} /></span>
                  <span className="text-xs text-muted-foreground">{place(e)} · {formatSize(e.size)} · borrada {formatRelative(e.deletedAt)}, se elimina {formatRelative(e.expiresAt)}</span>
                </span>
                <Button size="sm" disabled={busy} onClick={() => void op.run((b) => b.StartExtTrashRestore([e.id]))} aria-label={`Restaurar «${e.name}»`}><RotateCcw aria-hidden="true" /> Restaurar</Button>
              </li>
            ))}
          </ul>
        </Card>
      )}
      <OpDialog title="Papelera de skills" op={op} />
    </>
  );
}
