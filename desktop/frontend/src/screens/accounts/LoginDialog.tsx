import type { Account } from "../../bridge/types";
import { CommandBox } from "../../components/CommandBox";
import { OpDialog } from "../../components/op/OpDialog";
import type { Operation } from "../../hooks/useOperation";
import { accountLabel } from "../../lib/accounts";

/**
 * Qué hacer si no se pudo iniciar sesión desde la app (op:error con fallback). El mensaje ya propone las
 * acciones de la app (volver a intentarlo, una llave de acceso); esto es la alternativa en una terminal.
 */
function FallbackHint({ command }: { command: string }) {
  return (
    <div className="flex flex-col gap-2">
      <p><strong>O hazlo en una terminal:</strong> abre el comando de la cuenta y sigue las instrucciones de inicio de sesión de la herramienta.</p>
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
