import { useState } from "react";
import type { Account } from "../../bridge/types";
import { CheckField } from "../../components/fields";
import { Modal } from "../../components/Modal";
import { accountLabel } from "../../lib/accounts";

interface Props {
  account: Account;
  onSubmit: (logout: boolean) => void;
  onClose: () => void;
}

/** Pide las opciones de "quitar"; la confirmación de verdad la hace el backend con op:confirm. */
export function RemoveAccountDialog({ account, onSubmit, onClose }: Props) {
  const [logout, setLogout] = useState(false);
  return (
    <Modal title={`Quitar la cuenta «${accountLabel(account)}»`} onEscape={onClose}>
      <form className="form" onSubmit={(e) => { e.preventDefault(); onSubmit(logout); }}>
        <CheckField label="Cerrar también la sesión en el servicio (logout)" checked={logout} onChange={setLogout} />
        <div className="actions">
          <button type="button" className="btn" onClick={onClose} autoFocus>Cancelar</button>
          <button type="submit" className="btn btn-primary">Continuar…</button>
        </div>
      </form>
    </Modal>
  );
}
