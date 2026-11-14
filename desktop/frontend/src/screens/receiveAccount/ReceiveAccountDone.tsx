import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { Line } from "../../bridge/types";
import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { useAccounts } from "../../hooks/queries";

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
}

function KnownDestDone({ dest, result, onHome, homeLabel }: Props & { dest: ReceiveDest }) {
  const { tool, toolName, account } = dest;
  const bridge = useBridge();
  const accounts = useAccounts(tool).data;
  const acc = accounts?.find((a) => a.name === account) ?? accounts?.find((a) => a.main);
  const [status, setStatus] = useState<Line[] | null>(null);
  const tryNow = () => bridge.AuthStatus(tool, account).then(setStatus, (e: unknown) => setStatus([{ kind: "error", text: errorMessage(e) }]));
  const title = acc?.email ? `${toolName} ya está iniciado con ${acc.email}` : `${toolName} ya tiene tu cuenta`;
  return (
    <SuccessPanel title={title} next={[`Abre ${toolName} como siempre.`]}
      actions={<><Button variant="primary" onClick={onHome}>{homeLabel ?? "Volver al inicio"}</Button><Button onClick={tryNow}>Ver estado</Button></>}>
      <LineList lines={result} />
      {/* Solo el estado local (AuthStatus): las líneas del backend tal cual, sin "verificado". */}
      {status && (
        <section className="rounded-lg border border-border bg-surface-muted/60 p-4" aria-label="Estado">
          <LineList lines={status} />
          <p className="mt-2 text-xs text-muted-foreground">Es lo que dice la herramienta en este equipo; no comprueba la llave con el servicio.</p>
        </section>
      )}
    </SuccessPanel>
  );
}

export function ReceiveAccountDone(props: Props) {
  if (props.dest) return <KnownDestDone {...props} dest={props.dest} />;
  return (
    <SuccessPanel title="Tu cuenta ya está en este equipo" next={["Abre la herramienta como siempre."]}
      actions={<Button variant="primary" onClick={props.onHome}>{props.homeLabel ?? "Volver al inicio"}</Button>}>
      <LineList lines={props.result} />
    </SuccessPanel>
  );
}
