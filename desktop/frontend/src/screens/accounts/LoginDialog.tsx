import type { Account } from "../../bridge/types";
import { CommandBox } from "../../components/CommandBox";
import { OpDialog } from "../../components/op/OpDialog";
import type { Operation } from "../../hooks/useOperation";
import { accountLabel } from "../../lib/accounts";

/** Qué hacer si no se pudo iniciar sesión desde la app (op:error con fallback): en una terminal. */
function FallbackHint({ command }: { command: string }) {
  return (
    <div className="flex flex-col gap-2">
      <p><strong>Hazlo en una terminal:</strong> escribe este comando y sigue las instrucciones para iniciar sesión.</p>
      <CommandBox command={command} />
    </div>
  );
}

interface Props {
  op: Operation;
  account: Pick<Account, "email" | "command" | "name"> | null;
  onClosed?: () => void;
}

/**
 * Iniciar sesión en una cuenta (StartAccountLogin). El enlace del navegador se muestra con "Abrir enlace"
 * y nunca se abre solo; si la herramienta pide un código, el campo se vacía al enviarlo (OpDialog).
 */
export function LoginDialog({ op, account, onClosed }: Props) {
  const who = account ? accountLabel(account) : "";
  return (
    <OpDialog title={`Iniciar sesión en ${who}`} op={op} onClosed={onClosed}
      errorHint={op.state.fallback && account ? <FallbackHint command={account.command} /> : undefined} />
  );
}
