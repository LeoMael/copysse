import type { Account } from "../../bridge/types";
import { ChoiceCard } from "../../components/ChoiceCard";
import { EmptyState } from "../../components/EmptyState";
import { accountLabel, emailViaToken, VIA_TOKEN_HINT } from "../../lib/accounts";

export function accountStatus(a: Account): string {
  return a.loggedIn ? "Sesión iniciada" : "Sin iniciar";
}

interface Props {
  accounts: Account[];
  value: string;
  onChange: (name: string) => void;
  toolName: string;
}

/** Elegir cuenta con tarjetas: correo (o comando) y estado. */
export function AccountChoice({ accounts, value, onChange, toolName }: Props) {
  if (accounts.length === 0) {
    return <EmptyState title={`Se usará la cuenta de ${toolName} de este equipo.`}>No hay más cuentas configuradas.</EmptyState>;
  }
  return (
    <div className="choices" role="radiogroup" aria-label="Cuenta">
      {accounts.map((a) => (
        <ChoiceCard key={a.name} name="account" value={a.name} checked={a.name === value} onSelect={onChange}
          title={a.main ? `${accountLabel(a)} (principal)` : accountLabel(a)}>
          {a.email ? `Se abre con ${a.command}` : "Sin correo conocido"} · {accountStatus(a)}
          {emailViaToken(a) && <> · <span className="hint">{VIA_TOKEN_HINT}</span></>}
        </ChoiceCard>
      ))}
    </div>
  );
}
