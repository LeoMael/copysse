import { LineList } from "../../components/LineList";
import { ResumeCommands } from "../../components/op/ResumeCommands";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { Disclosure } from "../../components/ui/collapsible";
import type { OpState } from "../../hooks/opState";

export function ReceiveChatsDone({ state, dryRun, onHome }: { state: OpState; dryRun: boolean; onHome: { label: string; run: () => void } }) {
  const actions = <Button variant="primary" onClick={onHome.run}>{onHome.label}</Button>;
  if (dryRun) {
    return <SuccessPanel title="Simulación terminada: no se escribió nada" actions={actions}><LineList lines={state.result} /></SuccessPanel>;
  }
  return (
    <SuccessPanel title="Conversaciones listas en este equipo" actions={actions}>
      {state.resume.length > 0 && <p className="text-sm">Para continuar el chat, copia el comando y <strong>pégalo en una terminal</strong>:</p>}
      <ResumeCommands commands={state.resume} />
      <Disclosure label="Detalles"><LineList lines={state.result} /></Disclosure>
    </SuccessPanel>
  );
}
