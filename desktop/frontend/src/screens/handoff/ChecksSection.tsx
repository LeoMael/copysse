import { RefreshCw } from "lucide-react";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import { CheckField } from "../../components/form/CheckField";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { isProblem } from "../../lib/checks";
import { CheckSection } from "../doctor/CheckSection";
import { DoctorSummary } from "../doctor/DoctorSummary";
import { OkGroups } from "../doctor/OkGroups";
import type { HandoffState } from "./useHandoffForm";

/**
 * Apartado 7: la comprobación previa, que se hace sola con lo elegido (tmux, el agente, copysse, espacio…). Lo que
 * falla dice qué hacer; si falta copysse allí, «Subir copysse» lleva el de este equipo. Si el proyecto ya está en el
 * servidor, se puede reemplazar (confirmación de peligro).
 */
export function ChecksSection({ n, s }: { n: number; s: HandoffState }) {
  const { plan } = s;
  const list = plan.data?.checks ?? [];
  const busy = s.fix.state.phase === "starting" || s.fix.state.phase === "running";
  const pending = !s.project || !s.chat || !s.server;
  return (
    <FlowSection n={n} wide title="Comprobación" status={pending ? "pending" : plan.data?.ready ? "done" : "active"}
      description="copysse revisa el servidor con lo que has elegido, sin cambiar nada.">
      <ErrorNote message={plan.error} todo="comprueba que el servidor está encendido; después, «Volver a comprobar»." />
      {plan.loading && <div role="status" aria-label="Comprobando el servidor…" className="flex flex-col gap-3"><Skeleton className="h-[4.625rem]" /><Skeleton className="h-24" /></div>}
      {plan.data && <DoctorSummary checks={list} where="en tu servidor" />}
      <CheckSection title="Requiere atención" checks={list.filter(isProblem)} onFix={s.onFix} busy={busy} />
      {plan.data && <OkGroups checks={list} nameOf={() => s.server} />}
      {plan.data?.busy && (
        <CheckField label="Reemplazar el trabajo que hay allí" checked={s.form.replace} onChange={(replace) => s.patch({ replace })}
          hint="Se cierra su agente y se borra su carpeta, con lo que no hayas traído de vuelta. Antes lo confirmarás como peligro." />
      )}
      {!pending && (
        <div><Button size="sm" variant="ghost" onClick={plan.reload} disabled={plan.fetching}><RefreshCw aria-hidden="true" /> Volver a comprobar</Button></div>
      )}
    </FlowSection>
  );
}
