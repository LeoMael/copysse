import { useState } from "react";
import type { Account } from "../../bridge/types";
import { CheckField } from "../../components/form/CheckField";
import { Button } from "../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../components/ui/dialog";
import { accountLabel } from "../../lib/accounts";

interface Props {
  account: Account;
  onSubmit: (logout: boolean) => void;
  onClose: () => void;
}

/** Pide las opciones de "quitar"; la confirmación de verdad (de peligro) la hace el backend con op:confirm. */
export function RemoveAccountDialog({ account, onSubmit, onClose }: Props) {
  const [logout, setLogout] = useState(false);
  return (
    <Dialog open>
      <DialogContent title={`Quitar la cuenta «${accountLabel(account)}»`} onEscape={onClose}
        description="Antes de borrar nada verás qué se quita y tendrás que confirmarlo.">
        <CheckField label="Cerrar también la sesión en el servicio (logout)" checked={logout} onChange={setLogout} />
        <DialogFooter>
          <Button onClick={onClose} autoFocus data-autofocus>Cancelar</Button>
          <Button variant="primary" onClick={() => onSubmit(logout)}>Continuar…</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
