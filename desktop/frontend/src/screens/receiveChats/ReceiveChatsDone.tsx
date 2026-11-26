import { Callout } from "../../components/Callout";
import { LineList } from "../../components/LineList";
import { ResumeCommands } from "../../components/op/ResumeCommands";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import type { OpState } from "../../hooks/opState";

interface Props {
  state: OpState;
  dryRun: boolean;
  onHome: { label: string; run: () => void };
  /** Tras simular: traerlas de verdad con lo mismo elegido. */
  onReal: () => void;
}

const NEXT = [
  <>Pulsa <strong>Copiar</strong> en la conversación que quieras continuar.</>,
  "Pégalo en una terminal y pulsa Intro.",
  "La conversación sigue donde la dejaste, en la carpeta del proyecto de este equipo.",
];

/** Terminado: el comando para continuar cada chat, con su botón Copiar, y qué hacer con él. */
export function ReceiveChatsDone({ state, dryRun, onHome, onReal }: Props) {
  const actions = <Button variant="primary" onClick={onHome.run}>{onHome.label}</Button>;
  if (dryRun) {
    return (
      <SuccessPanel title="Simulación terminada: no se escribió nada" description="Esto es lo que habría hecho."
        actions={<><Button variant="primary" onClick={onReal}>Traer de verdad</Button><Button onClick={onHome.run}>{onHome.label}</Button></>}>
        <LineList lines={state.result} />
      </SuccessPanel>
    );
  }
  const resume = state.resume.length > 0;
  const forks = state.resumeFork.some(Boolean);
  return (
    <SuccessPanel title="Conversaciones listas en este equipo" description={resume ? "Para continuar un chat, copia su comando y pégalo en una terminal." : undefined}
      nextTitle="Para continuar" next={resume ? NEXT : []} actions={actions} details={state.result}>
      {forks && (
        <Callout title="Algunas son de otras personas del grupo">
          Al continuarlas se crea una rama tuya: su conversación no cambia, y la tuya se subirá al grupo como una nueva.
        </Callout>
      )}
      <ResumeCommands commands={state.resume} forkOf={state.resumeFork} />
      {!resume && <LineList lines={state.result} />}
    </SuccessPanel>
  );
}
