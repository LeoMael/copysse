import { ShieldCheck } from "lucide-react";
import type { Account } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { Button } from "../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../components/ui/dialog";
import { accountLabel } from "../../lib/accounts";

interface Props {
  account: Account;
  onConfirm: () => void;
  onClose: () => void;
}

/** Antes de la comprobación real (StartLiveCheck): explica que gasta un poco de la cuota y pide confirmar. */
export function LiveCheckDialog({ account, onConfirm, onClose }: Props) {
  return (
    <Dialog open>
      <DialogContent title={`Comprobar de verdad ${accountLabel(account)}`} onEscape={onClose}
        icon={<ShieldCheck className="size-5 text-primary" aria-hidden="true" />}>
        <p className="text-sm">
          El estado de la tarjeta solo dice lo que guarda este equipo: una llave caducada o revocada también aparece ahí.
          Para saber si funciona, copysse hace una petición mínima al servicio con esta cuenta.
        </p>
        <Callout tone="warn">Gasta un poco de la cuota de la cuenta (como enviar un mensaje muy corto).</Callout>
        <DialogFooter>
          <Button onClick={onClose} autoFocus data-autofocus>Cancelar</Button>
          <Button variant="primary" onClick={onConfirm}>Comprobar</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
