import { CircleCheck, RefreshCw } from "lucide-react";
import { useBridge } from "../../bridge/context";
import type { Check, Tool } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { Skeleton } from "../../components/Skeleton";
import { useLoad } from "../../hooks/useLoad";
import { useOperation } from "../../hooks/useOperation";
import { byTool, isProblem, problemSummary } from "../../lib/checks";
import { CheckItem } from "./CheckItem";

function toolName(tools: Tool[], id: string): string {
  return id ? (tools.find((t) => t.id === id)?.name ?? id) : "copysse";
}

function where(tools: Tool[], c: Check): string {
  return c.account ? `${toolName(tools, c.tool)} · cuenta ${c.account}` : toolName(tools, c.tool);
}

function Section({ title, checks, tools, onFix, busy }: { title: string; checks: Check[]; tools: Tool[]; onFix: (id: string) => void; busy: boolean }) {
  if (checks.length === 0) return null;
  return (
    <section className="card stack" aria-label={title}>
      <h2>{title}</h2>
      <ul className="checks">
        {checks.map((c) => <CheckItem key={c.id} check={c} where={where(tools, c)} onFix={onFix} busy={busy} />)}
      </ul>
    </section>
  );
}

function OkGroups({ checks, tools }: { checks: Check[]; tools: Tool[] }) {
  return (
    <section className="stack" aria-label="Comprobaciones correctas">
      {byTool(checks.filter((c) => c.level === "ok")).map(([tool, list]) => (
        <details key={tool} className="details card">
          <summary>
            <CircleCheck size={16} className="level-ok" aria-hidden="true" /> {toolName(tools, tool)}: {list.length === 1 ? "1 comprobación correcta" : `${list.length} comprobaciones correctas`}
          </summary>
          <ul className="checks">{list.map((c) => <CheckItem key={c.id} check={c} where="" onFix={() => {}} busy />)}</ul>
        </details>
      ))}
    </section>
  );
}

export function DoctorScreen() {
  const bridge = useBridge();
  const checks = useLoad(() => bridge.DoctorChecks(), "checks");
  const tools = useLoad(() => bridge.Tools(), "tools").data ?? [];
  const op = useOperation();
  const fix = (fixId: string) => void op.run((b) => b.StartFix(fixId));
  const list = checks.data ?? [];
  const busy = op.state.phase !== "idle";
  const problems = byTool(list.filter(isProblem)).flatMap(([, l]) => l);

  return (
    <div className="screen">
      <header className="screen-head">
        <h1>Diagnóstico</h1>
        <button type="button" className="btn" onClick={checks.reload} disabled={checks.loading}><RefreshCw size={16} aria-hidden="true" /> Volver a comprobar</button>
      </header>
      <ErrorNote message={checks.error} todo="pulsa «Volver a comprobar»; si sigue, reinicia la app." />
      {!checks.data && !checks.error && <Skeleton rows={4} label="Comprobando…" />}
      {checks.data && <p className="lead" role="status">{problemSummary(list) === "Todo bien" ? "✓ Todo bien." : `${problemSummary(list)} que revisar.`}</p>}
      <Section title="Requiere atención" checks={problems} tools={tools} onFix={fix} busy={busy} />
      <Section title="Opcional" checks={list.filter((c) => c.level === "info")} tools={tools} onFix={fix} busy={busy} />
      {checks.data && <OkGroups checks={list} tools={tools} />}
      <OpDialog title="Arreglar" op={op} onClosed={checks.reload} />
    </div>
  );
}
