import type { Line } from "../../bridge/types";
import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { useAllAccounts } from "../../hooks/queries";
import { accountLabel, findAccount } from "../../lib/accounts";
import { SetupNotice } from "../setup/SetupNotice";
import { AuthStatusView } from "./AuthStatusView";
import { useAuthStatus } from "./useAuthStatus";

/** Destino elegido a mano. null = "según el archivo": la herramienta y la cuenta las dice el resultado. */
export interface ReceiveDest {
  tool: string;
  toolName: string;
  account: string;
}

interface Props {
  dest: ReceiveDest | null;
  /** Incluye lo que respondió a "¿Borrar el archivo?" (borrado o recordatorio). */
  result: Line[];
  onHome: () => void;
  homeLabel?: string;
  /** Con qué se trajo, en una línea (por omisión, el archivo y su frase). */
  description?: string;
}

/**
 * Terminado: con quién quedó iniciada la herramienta, qué pasó con el archivo, cómo abrirla y, si falta,
 * preparar el equipo para que su comando funcione en cualquier terminal. «Ver estado» si se eligió la cuenta.
 */
export function ReceiveAccountDone({ dest, result, onHome, homeLabel = "Volver al inicio",
  description = "Sin navegador ni iniciar sesión: solo con el archivo y su frase de paso." }: Props) {
  const accounts = useAllAccounts().data;
  const acc = dest ? findAccount(accounts, dest.tool, dest.account) ?? findAccount(accounts, dest.tool, "") : undefined;
  const auth = useAuthStatus(dest?.tool ?? "", dest?.account ?? "");
  const title = !dest ? "Tu cuenta ya está en este equipo" : acc?.email ? `${dest.toolName} ya está iniciado en ${accountLabel(acc)}` : `${dest.toolName} ya tiene tu cuenta`;
  const open = acc ? <>Abre una terminal nueva y escribe <code className="rounded bg-surface-muted px-1 py-0.5">{acc.command}</code>, como siempre.</>
    : "Abre una terminal nueva y usa la herramienta como siempre (arriba dice con qué comando).";
  return (
    <SuccessPanel title={title} description={description} next={[open]}
      actions={<><Button variant="primary" onClick={onHome}>{homeLabel}</Button>{dest && <Button onClick={auth.check}>Ver estado</Button>}</>}>
      <LineList lines={result} />
      {auth.status && <AuthStatusView lines={auth.status} />}
      <SetupNotice tone="info" label="Usar la cuenta desde la terminal" title="Para abrir tus cuentas desde cualquier terminal" />
    </SuccessPanel>
  );
}
