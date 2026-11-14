import { MessagesSquare } from "lucide-react";
import type { BundleSummary } from "../../bridge/types";
import { ExperimentalBadge } from "../../components/ExperimentalBadge";
import { LineList } from "../../components/LineList";
import { useTools } from "../../hooks/queries";
import { formatRelative, formatSize, plural } from "../../lib/format";

const SHOWN = 5;

/** Resumen de InspectBundle en lenguaje llano, antes de importar. */
export function BundleSummaryView({ summary: s }: { summary: BundleSummary }) {
  const tool = useTools().data?.find((t) => t.id === s.tool);
  const total = s.sessions.reduce((n, x) => n + x.size, 0);
  const count = `${s.sessions.length} ${plural(s.sessions.length, "conversación", "conversaciones")}`;
  const rest = s.sessions.length - SHOWN;
  return (
    <section className="flex flex-col gap-3" aria-label="Contenido del archivo">
      <div className="flex items-start gap-3">
        <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-soft-foreground"><MessagesSquare className="size-4.5" aria-hidden="true" /></span>
        <div className="flex flex-col">
          <p className="flex flex-wrap items-center gap-2 text-sm font-semibold">
            {count} de {tool?.name || s.tool} {tool?.experimental && <ExperimentalBadge />}
          </p>
          <p className="text-[13px] text-muted-foreground">
            {formatSize(total)} · creadas en <span className="font-medium text-foreground">{s.sourceHost}</span> ({s.sourceOS}) {formatRelative(s.createdAt)}
          </p>
        </div>
      </div>
      <ul className="flex flex-col divide-y divide-border rounded-md border border-border">
        {s.sessions.slice(0, SHOWN).map((x) => (
          <li key={x.id} className="flex items-center justify-between gap-3 px-3 py-2 text-[13px]">
            <span className="truncate">{x.title || "(sin título)"}</span>
            <span className="shrink-0 text-xs text-muted-foreground">{formatSize(x.size)}</span>
          </li>
        ))}
        {rest > 0 && <li className="px-3 py-2 text-xs text-muted-foreground">y {rest} más</li>}
      </ul>
      <LineList lines={s.lines} />
    </section>
  );
}
