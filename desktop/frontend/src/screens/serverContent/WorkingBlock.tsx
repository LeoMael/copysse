import { MonitorUp } from "lucide-react";
import type { ServerWork } from "../../bridge/contentTypes";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { Button } from "../../components/ui/button";
import { HandoffList } from "../home/HandoffList";
import type { Navigate } from "../types";
import { Block } from "./Block";

/** «Trabajando allí»: los trabajos que pasaste al servidor (también los que trajiste y se quedaron), como en Inicio. */
export function WorkingBlock({ work, onNavigate }: { work: ServerWork; onNavigate: Navigate }) {
  return (
    <Block title="Trabajando allí" description="Los trabajos que pasaste al servidor desde este equipo.">
      {work.error && <ErrorNote message={`No se pudo mirar el trabajo: ${work.error}`} todo="comprueba en Mi servidor que el servidor responde." />}
      {work.handoffs.length > 0 && <HandoffList items={work.handoffs} onNavigate={onNavigate} />}
      {!work.error && work.handoffs.length === 0 && (
        <EmptyState icon={<MonitorUp />} title="Ahora no hay ningún trabajo en el servidor."
          action={<Button onClick={() => onNavigate({ screen: "handoff" })}>Pasar el trabajo al servidor</Button>}>
          Pásale una conversación y el agente la sigue allí aunque apagues este equipo.
        </EmptyState>
      )}
    </Block>
  );
}
