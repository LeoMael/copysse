import { CircleCheck, RefreshCw, TriangleAlert, Wrench } from "lucide-react";
import type { Check, Tool } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { Page, PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Disclosure } from "../../components/ui/collapsible";
import { Skeleton } from "../../components/ui/skeleton";
import { useChecks, useTools } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { byTool, isProblem, problemSummary } from "../../lib/checks";
import { cn } from "../../lib/cn";
import type { WizardProps } from "../types";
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
    <section className="flex flex-col gap-2" aria-label={title}>
      <h2 className="text-[13px] font-semibold text-muted-foreground">{title}</h2>
      <ul className="divide-y divide-border rounded-lg border border-border bg-surface shadow-xs">
        {checks.map((c) => <CheckItem key={c.id} check={c} where={where(tools, c)} onFix={onFix} busy={busy} />)}
      </ul>
    </section>
  );
}

function OkGroups({ checks, tools }: { checks: Check[]; tools: Tool[] }) {
  return (
    <section className="flex flex-col gap-2" aria-label="Comprobaciones correctas">
      <h2 className="text-[13px] font-semibold text-muted-foreground">Correcto</h2>
      <div className="flex flex-col divide-y divide-border rounded-lg border border-border bg-surface px-4 py-1 shadow-xs">
        {byTool(checks.filter((c) => c.level === "ok")).map(([tool, list]) => (
          <Disclosure key={tool} className="py-2" label={<><CircleCheck className="size-4 text-success" aria-hidden="true" /> {toolName(tools, tool)}: {list.length === 1 ? "1 comprobación correcta" : `${list.length} comprobaciones correctas`}</>}>
            <ul className="-mx-4 divide-y divide-border">{list.map((c) => <CheckItem key={c.id} check={c} where="" onFix={() => {}} busy />)}</ul>
          </Disclosure>
        ))}
      </div>
    </section>
  );
}

function Summary({ checks }: { checks: Check[] }) {
  const ok = !checks.some(isProblem);
  return (
    <div className={cn("flex items-center gap-3 rounded-lg border px-4 py-3.5", ok ? "border-success/25 bg-success-soft" : "border-warning/30 bg-warning-soft")}>
      {ok ? <CircleCheck className="size-5 text-success" aria-hidden="true" /> : <TriangleAlert className="size-5 text-warning" aria-hidden="true" />}
      <p className="text-[15px] font-semibold" role="status">{ok ? "Todo bien." : `${problemSummary(checks)} que revisar.`}</p>
    </div>
  );
}

export function DoctorScreen({ onNavigate }: WizardProps) {
  const checks = useChecks();
  const tools = useTools().data ?? [];
  const op = useOperation();
  const fix = (fixId: string) => void op.run((b) => b.StartFix(fixId));
  const list = checks.data ?? [];
  const busy = op.state.phase !== "idle";
  const problems = byTool(list.filter(isProblem)).flatMap(([, l]) => l);
  return (
    <Page>
      <PageHeader title="Diagnóstico" description="Qué tal está copysse en este equipo y qué se puede arreglar con un clic."
        actions={<>
          <Button onClick={() => onNavigate({ screen: "setup" })}><Wrench aria-hidden="true" /> Preparar este equipo</Button>
          <Button onClick={checks.reload} disabled={checks.fetching}><RefreshCw className={cn(checks.fetching && "animate-spin")} aria-hidden="true" /> Volver a comprobar</Button>
        </>} />
      <div className="flex flex-col gap-6">
        <ErrorNote message={checks.error} todo="pulsa «Volver a comprobar»; si sigue, reinicia la app." />
        {checks.loading && <div className="flex flex-col gap-3" role="status" aria-label="Comprobando…"><Skeleton className="h-14" /><Skeleton className="h-40" /></div>}
        {checks.data && <Summary checks={list} />}
        <Section title="Requiere atención" checks={problems} tools={tools} onFix={fix} busy={busy} />
        <Section title="Opcional" checks={list.filter((c) => c.level === "info")} tools={tools} onFix={fix} busy={busy} />
        {checks.data && <OkGroups checks={list} tools={tools} />}
      </div>
      <OpDialog title="Arreglar" op={op} />
    </Page>
  );
}
