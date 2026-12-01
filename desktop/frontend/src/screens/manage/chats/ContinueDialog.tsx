import type { LocalChat } from "../../../bridge/chatTypes";
import { Callout } from "../../../components/Callout";
import { CommandBox } from "../../../components/CommandBox";
import { Button } from "../../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../../components/ui/dialog";
import { sessionTitle } from "../../../lib/format";

interface Props {
  chat: LocalChat;
  /** Traer de vuelta el trabajo que la tiene traspasada. */
  onBack: () => void;
  onClose: () => void;
}

function HandedOff({ chat, onBack }: Pick<Props, "chat" | "onBack">) {
  const server = chat.handoff?.server;
  return (
    <Callout tone="warn" title={server ? `Está trabajando en ${server}` : "Esta conversación llegó de otro equipo"}>
      <p>{server
        ? "Si la continúas aquí, las dos partes se separan: lo que escriba el agente de allí no estará en esta, ni al revés."
        : "La pasaron a este equipo para trabajar en ella: si la continúas por tu cuenta, al devolverla puede haber dos versiones."}</p>
      {server && <div><Button size="sm" onClick={onBack}>Traer el trabajo de vuelta…</Button></div>}
    </Callout>
  );
}

/** «Continuar»: la orden para copiar en una terminal y, si está traspasada, el aviso antes. */
export function ContinueDialog({ chat, onBack, onClose }: Props) {
  return (
    <Dialog open>
      <DialogContent title="Continuar la conversación" description={`«${sessionTitle(chat.title)}»`} onEscape={onClose}>
        {chat.handoff && <HandedOff chat={chat} onBack={onBack} />}
        <p className="text-[0.8125rem] text-muted-foreground">Copia esta orden y pégala en una terminal de este equipo:</p>
        <CommandBox command={chat.resume} label="Orden para continuar" />
        <DialogFooter><Button onClick={onClose} autoFocus data-autofocus>Cerrar</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
