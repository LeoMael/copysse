import { ShieldCheck } from "lucide-react";
import type { BundleSummary } from "../../bridge/types";
import { LineList } from "../../components/LineList";
import { SessionTitles } from "../../components/SessionTitles";
import { ToolLabel } from "../../components/tool/ToolLabel";
import { useTools } from "../../hooks/queries";
import { conversationsText, formatRelative, formatSize } from "../../lib/format";
import { toolName } from "../../lib/tools";
import { Fact } from "./Fact";
import { osName } from "./osName";

/** Qué trae el paquete en una línea: «2 conversaciones de [CC] Claude Code · 2.7 MB». */
export function BundleContents({ summary: s }: { summary: BundleSummary }) {
  const tool = useTools().data?.find((t) => t.id === s.tool) ?? { id: s.tool, name: toolName(s.tool), experimental: false };
  const n = s.sessions.length;
  return (
    <span className="flex flex-wrap items-center gap-x-1.5 gap-y-1">
      {conversationsText(n)} de <ToolLabel tool={tool} size="sm" className="align-middle" /> · {formatSize(s.sessions.reduce((t, x) => t + x.size, 0))}
    </span>
  );
}

/**
 * Resumen de InspectBundle en llano, antes de traer nada: de dónde viene, qué trae y si está íntegro
 * (InspectBundle ya lo verificó: si estuviera dañado habría fallado). Las líneas del backend, tal cual.
 */
export function BundleSummaryView({ summary: s }: { summary: BundleSummary }) {
  const ok = s.lines.filter((l) => l.kind === "ok");
  const extras = [s.hasMemory ? "memoria del proyecto" : "", s.hasCheckpoints ? "puntos de restauración" : ""].filter(Boolean);
  return (
    <section className="flex flex-col gap-4" aria-label="Contenido del archivo">
      <dl className="flex flex-col divide-y divide-border">
        <Fact term="Viene de"><strong className="font-medium">{s.sourceHost || "otro equipo"}</strong> ({osName(s.sourceOS)}) · creado {formatRelative(s.createdAt)}</Fact>
        <Fact term="Trae"><BundleContents summary={s} /></Fact>
        <Fact term="Además">{extras.length ? `Incluye ${extras.join(" y ")}.` : "Solo las conversaciones."}</Fact>
        <Fact term="Comprobación">
          <span className="flex items-start gap-1.5 text-success"><ShieldCheck className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
            <span>{ok.map((l) => l.text).join(" ") || "Íntegro: verificado al abrirlo."}</span></span>
        </Fact>
      </dl>
      <SessionTitles sessions={s.sessions} shown={4} label="Conversaciones del archivo" />
      <LineList lines={s.lines.filter((l) => l.kind !== "ok")} label="Avisos del archivo" />
    </section>
  );
}
