import { Stethoscope, Wrench } from "lucide-react";
import { Card } from "../../components/ui/card";
import { useChecks, useSetupPlan } from "../../hooks/queries";
import { checksStatus } from "../../lib/checks";
import { setupStatus } from "../setup/setupPlan";
import type { Navigate } from "../types";
import { StatusRow } from "./StatusRow";

/** «Este equipo» en Inicio: diagnóstico y preparación, cada uno con su estado y su pantalla. */
export function DeviceStatus({ onNavigate }: { onNavigate: Navigate }) {
  const checks = useChecks().data;
  const setup = useSetupPlan().data;
  return (
    <Card className="grid divide-border overflow-hidden @max-3xl:divide-y @3xl:grid-cols-2 @3xl:divide-x">
      <StatusRow icon={Stethoscope} title="Diagnóstico" desc="Qué tal está copysse aquí y qué se arregla con un clic"
        status={checks && checksStatus(checks)} onClick={() => onNavigate({ screen: "doctor" })} />
      <StatusRow icon={Wrench} title="Preparar este equipo" desc="Lo que copysse necesita en este equipo, de una vez"
        status={setup && setupStatus(setup)} onClick={() => onNavigate({ screen: "setup" })} />
    </Card>
  );
}
