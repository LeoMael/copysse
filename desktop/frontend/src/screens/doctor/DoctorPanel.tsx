import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { ReloadButton } from "../../components/shell/ReloadButton";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { Skeleton } from "../../components/ui/skeleton";
import { useChecks, useTools } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { byTool, isProblem } from "../../lib/checks";
import { toolNameIn } from "../../lib/tools";
import { CheckSection } from "./CheckSection";
import { DoctorSummary } from "./DoctorSummary";
import { OkGroups } from "./OkGroups";

function Loading() {
  return (
    <div className="flex flex-col gap-4" role="status" aria-label="Comprobando…">
      <Skeleton className="h-[4.625rem]" /><Skeleton className="h-40" /><Skeleton className="h-24" />
    </div>
  );
}

/** Diagnóstico: arriba el resumen y los avisos (agrupados por herramienta) con su arreglo; lo correcto, plegado. */
export function DoctorPanel() {
  const checks = useChecks();
  const tools = useTools().data ?? [];
  const op = useOperation();
  const fix = (fixId: string) => void op.run((b) => b.StartFix(fixId));
  const nameOf = (id: string) => (id ? toolNameIn(tools, id) : "copysse");
  const list = checks.data ?? [];
  const busy = op.state.phase !== "idle";
  const problems = byTool(list.filter(isProblem)).flatMap(([, l]) => l);
  return (
    <section aria-label="Diagnóstico" className="flex flex-col gap-4">
      <SectionHeader title="Diagnóstico"><ReloadButton query={checks} label="Volver a comprobar" /></SectionHeader>
      <div className="flex flex-col gap-6">
        <ErrorNote message={checks.error} todo="pulsa «Volver a comprobar»; si sigue, reinicia la app." />
        {checks.loading && <Loading />}
        {checks.data && <DoctorSummary checks={list} />}
        <CheckSection title="Requiere atención" checks={problems} nameOf={nameOf} onFix={fix} busy={busy} />
        <CheckSection title="Opcional" hint="No hace falta para usar la app." checks={list.filter((c) => c.level === "info")} nameOf={nameOf} onFix={fix} busy={busy} />
        {checks.data && <OkGroups checks={list} nameOf={nameOf} />}
      </div>
      <OpDialog title="Arreglar" op={op} />
    </section>
  );
}
