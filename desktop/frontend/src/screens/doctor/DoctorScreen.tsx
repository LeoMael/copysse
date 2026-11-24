import { RefreshCw, Wrench } from "lucide-react";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useChecks, useTools } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { byTool, isProblem } from "../../lib/checks";
import { cn } from "../../lib/cn";
import { toolNameIn } from "../../lib/tools";
import type { WizardProps } from "../types";
import { CheckSection } from "./CheckSection";
import { DoctorSummary } from "./DoctorSummary";
import { OkGroups } from "./OkGroups";

function Loading() {
  return (
    <div className="flex flex-col gap-4" role="status" aria-label="Comprobando…">
      <Skeleton className="h-[74px]" /><Skeleton className="h-40" /><Skeleton className="h-24" />
    </div>
  );
}

/** Diagnóstico: arriba el resumen y los avisos (agrupados por herramienta) con su arreglo; lo correcto, plegado. */
export function DoctorScreen({ onNavigate }: WizardProps) {
  const checks = useChecks();
  const tools = useTools().data ?? [];
  const op = useOperation();
  const fix = (fixId: string) => void op.run((b) => b.StartFix(fixId));
  const nameOf = (id: string) => (id ? toolNameIn(tools, id) : "copysse");
  const list = checks.data ?? [];
  const busy = op.state.phase !== "idle";
  const problems = byTool(list.filter(isProblem)).flatMap(([, l]) => l);
  return (
    <Page size="full">
      <PageHeader title="Diagnóstico" description="Qué tal está copysse en este equipo y qué se puede arreglar con un clic."
        actions={<>
          <Button onClick={() => onNavigate({ screen: "setup" })}><Wrench aria-hidden="true" /> Preparar este equipo</Button>
          <Button onClick={checks.reload} disabled={checks.fetching}><RefreshCw className={cn(checks.fetching && "animate-spin")} aria-hidden="true" /> Volver a comprobar</Button>
        </>} />
      <div className="flex flex-col gap-6">
        <ErrorNote message={checks.error} todo="pulsa «Volver a comprobar»; si sigue, reinicia la app." />
        {checks.loading && <Loading />}
        {checks.data && <DoctorSummary checks={list} />}
        <CheckSection title="Requiere atención" checks={problems} nameOf={nameOf} onFix={fix} busy={busy} />
        <CheckSection title="Opcional" hint="No hace falta para usar la app." checks={list.filter((c) => c.level === "info")} nameOf={nameOf} onFix={fix} busy={busy} />
        {checks.data && <OkGroups checks={list} nameOf={nameOf} />}
      </div>
      <OpDialog title="Arreglar" op={op} />
    </Page>
  );
}
