import { useState } from "react";
import type { Server } from "../../../bridge/serverTypes";
import { CheckField } from "../../../components/form/CheckField";
import { Button } from "../../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../../components/ui/dialog";

interface Props {
  server: Server;
  onSubmit: (purge: boolean) => void;
  onClose: () => void;
}

/** Pide las opciones de quitar el servidor; la confirmación de verdad (de peligro si se borra) la hace el backend. */
export function RemoveServerDialog({ server, onSubmit, onClose }: Props) {
  const [purge, setPurge] = useState(false);
  return (
    <Dialog open>
      <DialogContent title={`Quitar ${server.name} de este equipo`} onEscape={onClose}
        description="Este equipo olvida el servidor y las llaves de sus workspaces. Lo que hay en el servidor se queda, salvo que marques lo de abajo.">
        <CheckField label="Borrar también todo lo que hay en el servidor" checked={purge} onChange={setPurge}
          hint="Conversaciones y entregas de cuenta, también para tus otros equipos. No se puede deshacer." />
        <DialogFooter>
          <Button onClick={onClose} autoFocus data-autofocus>Cancelar</Button>
          <Button variant="primary" onClick={() => onSubmit(purge)}>Continuar…</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
