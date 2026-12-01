import type { RemoteHandoff } from "../../../bridge/sessionTypes";
import { CommandBox } from "../../../components/CommandBox";
import { ErrorNote } from "../../../components/ErrorNote";
import { Button } from "../../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../../components/ui/dialog";
import { handoffName } from "./sessionText";

/** «Entrar»: la orden para ver y hablar con el agente en una terminal. */
export function EnterDialog({ handoff: h, server, onClose }: { handoff: RemoteHandoff; server: string; onClose: () => void }) {
  return (
    <Dialog open>
      <DialogContent title={`Entrar en ${handoffName(h)}`} description={`El agente está en ${server}, en una sesión que sigue aunque cierres la terminal.`} onEscape={onClose}>
        {h.attach
          ? <>
            <p className="text-[0.8125rem] text-muted-foreground">Copia esta orden y pégala en una terminal de este equipo. Para salir sin parar al agente: Ctrl+B y después D.</p>
            <CommandBox command={h.attach} label="Orden para entrar" />
          </>
          : <ErrorNote message="Ya no está en una sesión en la que se pueda entrar." />}
        <DialogFooter><Button onClick={onClose} autoFocus data-autofocus>Cerrar</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
