import { Server, Stethoscope, Wrench } from "lucide-react";
import { Card } from "../../components/ui/card";
import { useChecks, useSetupPlan } from "../../hooks/queries";
import { defaultServer, personalServers, useServerChecks, useServers } from "../../hooks/serverQueries";
import { checksStatus } from "../../lib/checks";
import { serverStatus } from "../../lib/server";
import { setupStatus } from "../setup/setupPlan";
import type { Navigate } from "../types";
import { StatusRow } from "./StatusRow";

/** «Mi servidor» en Inicio: sin preparar, sin conexión o lo que diga su revisión (que se guarda unos minutos). */
function ServerRow({ onNavigate }: { onNavigate: Navigate }) {
  const servers = personalServers(useServers().data);
  const server = defaultServer(servers);
  const checks = useServerChecks(server?.name);
  const desc = server ? `${server.name}: tus conversaciones y tu cuenta, cifradas` : "Guarda tus conversaciones y tu cuenta, cifradas, en tu servidor";
  return <StatusRow icon={Server} title="Mi servidor" desc={desc} status={serverStatus(servers, checks.data, checks.error)}
    onClick={() => onNavigate({ screen: "server" })} />;
}

/** «Este equipo» en Inicio: diagnóstico, preparación y tu servidor, cada uno con su estado y su pantalla. */
export function DeviceStatus({ onNavigate }: { onNavigate: Navigate }) {
  const checks = useChecks().data;
  const setup = useSetupPlan().data;
  return (
    <Card className="grid divide-border overflow-hidden @max-5xl:divide-y @5xl:grid-cols-3 @5xl:divide-x">
      <StatusRow icon={Stethoscope} title="Diagnóstico" desc="Qué tal está copysse aquí y qué se arregla con un clic"
        status={checks && checksStatus(checks)} onClick={() => onNavigate({ screen: "doctor" })} />
      <StatusRow icon={Wrench} title="Preparar este equipo" desc="Lo que copysse necesita en este equipo, de una vez"
        status={setup && setupStatus(setup)} onClick={() => onNavigate({ screen: "setup" })} />
      <ServerRow onNavigate={onNavigate} />
    </Card>
  );
}
