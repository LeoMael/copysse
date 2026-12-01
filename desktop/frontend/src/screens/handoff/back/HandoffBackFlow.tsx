import { ArrowDownToLine, Inbox } from "lucide-react";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { FlowGrid, FlowStack } from "../../../components/flow/FlowGrid";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import { Skeleton } from "../../../components/ui/skeleton";
import type { Navigate } from "../../types";
import { BackConflicts } from "./BackConflicts";
import { BackDone } from "./BackDone";
import { BackKeepSection, BackPlanSection, BackStopSection } from "./BackSections";
import { useHandoffBack } from "./useHandoffBack";

/**
 * Traer de vuelta un trabajo del servidor: lo que va a pasar, cerrar el agente si sigue y qué queda allí. Al terminar,
 * el éxito o, si los dos lados cambiaron lo mismo, la pantalla de conflictos.
 */
export function HandoffBackFlow({ id, onNavigate }: { id: string; onNavigate: Navigate }) {
  const s = useHandoffBack(id);
  const { state } = s.op;
  if (state.phase === "done" && state.back) {
    return state.back.conflicts.length > 0
      ? <BackConflicts back={state.back} result={state.result} onNavigate={onNavigate} />
      : <BackDone back={state.back} result={state.result} onNavigate={onNavigate} />;
  }
  if (s.list.error) return <ErrorNote message={s.list.error} todo="vuelve a Inicio y ábrelo otra vez; si sigue, mira el diagnóstico en Este equipo." />;
  if (s.list.loading) return <div role="status" aria-label="Cargando…" className="flex flex-col gap-3"><Skeleton className="h-24" /><Skeleton className="h-32" /></div>;
  if (!s.entry) {
    return (
      <EmptyState icon={<Inbox />} title="Ese trabajo ya no está en el servidor"
        action={<Button onClick={() => onNavigate({ screen: "home" })}>Volver al inicio</Button>}>
        Puede que ya lo trajeras de vuelta desde otra ventana o desde la terminal.
      </EmptyState>
    );
  }
  const running = state.phase === "starting" || state.phase === "running";
  return (
    <>
      <FlowGrid>
        {s.entry.error && <ErrorNote message={`No se pudo preguntar al servidor: ${s.entry.error}`} todo="comprueba que está encendido antes de traerlo." />}
        <BackPlanSection s={s} />
        <FlowStack><BackStopSection s={s} /><BackKeepSection s={s} /></FlowStack>
      </FlowGrid>
      <ActionBar hint={s.mustStop ? "Marca «Cerrar el agente» o espera a que termine." : "Antes verás el plan y lo confirmarás."}>
        <Button onClick={() => onNavigate({ screen: "home" })}>Cancelar</Button>
        <Button variant="primary" onClick={s.submit} disabled={running || s.mustStop}><ArrowDownToLine aria-hidden="true" /> Traer de vuelta</Button>
      </ActionBar>
      <OpDialog title="Traer de vuelta el trabajo" op={s.op} inlineDone />
    </>
  );
}
