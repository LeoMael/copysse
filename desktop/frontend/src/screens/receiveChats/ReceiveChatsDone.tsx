import { LineList } from "../../components/LineList";
import { ResumeCommands } from "../../components/op/ResumeCommands";
import { SuccessPanel } from "../../components/SuccessPanel";
import type { OpState } from "../../hooks/opState";

export function ReceiveChatsDone({ state, dryRun, onHome }: { state: OpState; dryRun: boolean; onHome: () => void }) {
  const actions = <button type="button" className="btn btn-primary" onClick={onHome}>Volver al inicio</button>;
  if (dryRun) {
    return (
      <SuccessPanel title="Simulación terminada: no se escribió nada" actions={actions}>
        <LineList lines={state.result} />
      </SuccessPanel>
    );
  }
  return (
    <SuccessPanel title="Conversaciones listas en este equipo" actions={actions}>
      {state.resume.length > 0 && <p>Para continuar el chat, copia el comando y <strong>pégalo en una terminal</strong>:</p>}
      <ResumeCommands commands={state.resume} />
      <details className="details">
        <summary>Detalles</summary>
        <LineList lines={state.result} />
      </details>
    </SuccessPanel>
  );
}
