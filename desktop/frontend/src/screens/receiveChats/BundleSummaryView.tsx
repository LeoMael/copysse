import { useBridge } from "../../bridge/context";
import type { BundleSummary } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { ExperimentalBadge } from "../../components/ExperimentalBadge";
import { LineList } from "../../components/LineList";
import { Skeleton } from "../../components/Skeleton";
import { useLoad, type Loaded } from "../../hooks/useLoad";
import { formatRelative, formatSize } from "../../lib/format";

/** Resumen de InspectBundle en lenguaje llano, antes de importar. */
export function BundleSummaryView({ bundle }: { bundle: Loaded<BundleSummary | null> }) {
  const bridge = useBridge();
  const tools = useLoad(() => bridge.Tools(), "tools");
  if (bundle.error) return <ErrorNote message={bundle.error} todo="pide que te vuelvan a enviar el archivo o elige otro (Atrás)." />;
  const s = bundle.data;
  if (!s || bundle.loading) return <Skeleton rows={3} label="Revisando el archivo…" />;
  const tool = tools.data?.find((t) => t.id === s.tool);
  const total = s.sessions.reduce((n, x) => n + x.size, 0);
  const count = s.sessions.length === 1 ? "1 conversación" : `${s.sessions.length} conversaciones`;

  return (
    <section className="card stack" aria-label="Contenido del archivo">
      <p className="lead">
        {count} de <strong>{tool?.name || s.tool}</strong> {tool?.experimental && <ExperimentalBadge />} ({formatSize(total)}),
        creadas en <strong>{s.sourceHost}</strong> {formatRelative(s.createdAt)}.
      </p>
      <ul className="bundle-sessions">
        {s.sessions.map((x) => (
          <li key={x.id}>{x.title || "(sin título)"} <span className="hint">{formatSize(x.size)}</span></li>
        ))}
      </ul>
      <p className="muted">
        Trae memoria del proyecto: {s.hasMemory ? "sí" : "no"} · Trae puntos de restauración: {s.hasCheckpoints ? "sí" : "no"}
      </p>
      <LineList lines={s.lines} />
      <details className="details">
        <summary>Detalles</summary>
        <p className="mono">{s.sourceHost} · {s.sourceOS}</p>
      </details>
    </section>
  );
}
