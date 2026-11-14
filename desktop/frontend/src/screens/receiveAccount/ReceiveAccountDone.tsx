import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { Line } from "../../bridge/types";
import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import { useLoad } from "../../hooks/useLoad";

/** Destino elegido a mano. null = "Según el archivo": la herramienta y la cuenta las dice el resultado. */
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
}

function HomeButton({ onHome }: { onHome: () => void }) {
  return <button type="button" className="btn btn-primary" onClick={onHome}>Volver al inicio</button>;
}

function KnownDestDone({ dest, result, onHome }: Props & { dest: ReceiveDest }) {
  const { tool, toolName, account } = dest;
  const bridge = useBridge();
  const accounts = useLoad(() => bridge.Accounts(tool), `done:${tool}`);
  const acc = accounts.data?.find((a) => a.name === account) ?? accounts.data?.find((a) => a.main);
  const [status, setStatus] = useState<Line[] | null>(null);
  const tryNow = () =>
    bridge.AuthStatus(tool, account).then(setStatus, (e: unknown) => setStatus([{ kind: "error", text: errorMessage(e) }]));
  const title = acc?.email ? `${toolName} ya está iniciado con ${acc.email}` : `${toolName} ya tiene tu cuenta`;

  return (
    <SuccessPanel title={title} next={[`Abre ${toolName} como siempre.`]}
      actions={<>
        <button type="button" className="btn" onClick={tryNow}>Probar ahora</button>
        <HomeButton onHome={onHome} />
      </>}>
      <LineList lines={result} />
      {status && <section className="card" aria-label="Prueba"><LineList lines={status} /></section>}
    </SuccessPanel>
  );
}

export function ReceiveAccountDone(props: Props) {
  if (props.dest) return <KnownDestDone {...props} dest={props.dest} />;
  return (
    <SuccessPanel title="Tu cuenta ya está en este equipo" next={["Abre la herramienta como siempre."]}
      actions={<HomeButton onHome={props.onHome} />}>
      <LineList lines={props.result} />
    </SuccessPanel>
  );
}
