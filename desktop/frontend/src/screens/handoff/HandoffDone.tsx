import type { HandoffStarted } from "../../bridge/handoffTypes";
import type { Line } from "../../bridge/types";
import { CommandBox } from "../../components/CommandBox";
import { CopyButton } from "../../components/CopyButton";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import type { Navigate } from "../types";

interface Props {
  started: HandoffStarted | null;
  result: Line[];
  onNavigate: Navigate;
}

/** Terminado: el trabajo sigue en el servidor, cómo ver el agente y cómo traerlo de vuelta. */
export function HandoffDone({ started, result, onNavigate }: Props) {
  const server = started?.server ?? "tu servidor";
  return (
    <SuccessPanel title={`El trabajo sigue en ${server}`} details={result}
      description={`El agente continúa «${started?.title ?? "la conversación"}» en ${server}, dentro de una sesión de tmux que no se cierra aunque apagues este equipo.`}
      next={[
        <>Para verlo trabajar: <strong>Copiar comando para ver el agente</strong> y pégalo en una terminal (o en SSHorus).</>,
        <>Mientras tanto, no abras esta conversación en este equipo.</>,
        <>Cuando termine: <strong>Inicio</strong> → <strong>Trabajando en tu servidor</strong> → <strong>Traer de vuelta</strong>.</>,
      ]}
      actions={<>
        <Button variant="primary" onClick={() => onNavigate({ screen: "home" })}>Volver al inicio</Button>
        {started?.attach && <CopyButton text={started.attach} label="Copiar comando para ver el agente" />}
      </>}>
      {started?.attach && <CommandBox command={started.attach} label="Comando para ver el agente" />}
      {started?.workDir && <p className="text-[0.8125rem] text-muted-foreground">Carpeta en el servidor: {started.workDir}</p>}
    </SuccessPanel>
  );
}
