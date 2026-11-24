import { AccountPicker } from "../../components/account/AccountPicker";
import { CheckField } from "../../components/form/CheckField";
import type { AccountChoice } from "../../hooks/useAccountChoice";

interface Props {
  /** Instalar en una cuenta elegida aquí; si no, en la que diga el paquete (o en la principal). */
  override: boolean;
  onOverride: (on: boolean) => void;
  choice: AccountChoice;
}

/** Cuenta de destino (y con ella la herramienta). Sin marcar: lo que diga el archivo. */
export function ImportTarget({ override, onOverride, choice }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <CheckField label="Traerlas a otra cuenta" checked={override} onChange={onOverride} disabled={!choice.value}
        hint="Sin marcar, van a la herramienta y la cuenta que dice el archivo (o a la principal)." />
      {override && <AccountPicker groups={choice.groups} value={choice.value} onChange={choice.set} label="Cuenta de destino" className="pl-6.5" />}
    </div>
  );
}
