import { Check, Eye, Minus, TriangleAlert } from "lucide-react";
import type { ExtCellState, ExtColumn, ExtItem, ExtMatrix } from "../../../bridge/extTypes";
import { ErrorNote } from "../../../components/ErrorNote";
import { ExtBadges } from "../../../components/ext/ExtBadges";
import { PlaceName } from "../../../components/ext/PlaceName";
import { usePlaces, type Places } from "../../../components/ext/usePlaces";
import { LineList } from "../../../components/LineList";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Skeleton } from "../../../components/ui/skeleton";
import type { Query } from "../../../hooks/useQuery";
import { cn } from "../../../lib/cn";

const CELL: Record<ExtCellState, { label: string; icon: typeof Check; className: string }> = {
  same: { label: "Igual", icon: Check, className: "text-success" },
  differs: { label: "Distinta", icon: TriangleAlert, className: "text-warning-foreground" },
  missing: { label: "Falta", icon: Minus, className: "text-muted-foreground" },
  info: { label: "Solo se ve", icon: Eye, className: "text-muted-foreground" },
};

function Cell({ state }: { state: ExtCellState }) {
  const { label, icon: Icon, className } = CELL[state];
  return <span className={cn("inline-flex items-center gap-1.5 text-[0.8125rem]", className)}><Icon className="size-3.5" aria-hidden="true" /> {label}</span>;
}

function Head({ columns, places }: { columns: ExtColumn[]; places: Places }) {
  return (
    <thead className="border-b border-border bg-surface-muted fill:sticky fill:top-0 fill:z-20">
      <tr>
        <th scope="col" className="sticky left-0 z-10 bg-surface-muted px-4 py-2 font-medium">Skill</th>
        {columns.map((c) => (
          <th key={`${c.tool}/${c.account}/${c.scope}`} scope="col" className="px-3 py-2 font-medium">
            <span className="flex min-w-28 items-center gap-2"><ToolIcon tool={c.tool} size="sm" /><PlaceName className="text-xs break-words" tool={places.tool(c.tool)} who={places.who(c)} /></span>
          </th>
        ))}
      </tr>
    </thead>
  );
}

/** Cada skill en cada cuenta: igual, distinta o falta. Se compara con la primera cuenta donde está. */
export function SkillsMatrix({ matrix, shown }: { matrix: Query<ExtMatrix>; shown: ExtItem[] }) {
  const places = usePlaces();
  const m = matrix.data;
  if (!m) return matrix.error ? <ErrorNote message={matrix.error} todo="pulsa «Volver a mirar»." /> : <div role="status" aria-label="Comparando…"><Skeleton className="h-64" /></div>;
  const rows = m.rows.filter((r) => shown.some((x) => x.key === r.key && x.origin === r.origin && x.project === r.project));
  return (
    <div className="flex flex-col gap-2 fill:min-h-0 fill:flex-1">
      <p className="text-[0.8125rem] text-muted-foreground">«Igual» y «Distinta» se miden con la primera cuenta, de izquierda a derecha, donde está. Lo que solo se muestra (plugins, nube) no se compara.</p>
      <LineList lines={m.warnings} label="Avisos de la comparación" />
      <div className="overflow-x-auto rounded-lg relative fill:min-h-24 fill:overflow-y-auto border border-border bg-surface" tabIndex={0} role="region" aria-label="Comparación entre cuentas">
        <table className="w-full text-left text-sm">
          <Head columns={m.columns} places={places} />
          <tbody className="divide-y divide-border">
            {rows.map((r) => {
              const items = r.cells.flatMap((c) => c.item ?? []);
              return (
                <tr key={`${r.key}/${r.origin}/${r.project}`}>
                  <th scope="row" className="sticky left-0 max-w-64 bg-surface px-4 py-2 font-medium">
                    <span className="flex flex-col items-start gap-1"><span className="break-all">{r.name}</span>
                      <span className="flex flex-wrap gap-1"><ExtBadges kind={r.kind} origin={r.origin} runsCode={items.some((x) => x.runsCode)} secrets={items.some((x) => x.hasSecrets)} /></span></span>
                  </th>
                  {r.cells.map((c, i) => <td key={i} className="px-3 py-2"><Cell state={c.state} /></td>)}
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}
