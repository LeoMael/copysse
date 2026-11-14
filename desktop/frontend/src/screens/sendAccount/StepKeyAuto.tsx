import { LoaderCircle } from "lucide-react";
import { useBridge } from "../../bridge/context";
import { ExperimentalBadge } from "../../components/ExperimentalBadge";
import { LineList } from "../../components/LineList";
import { InputPrompt } from "../../components/op/InputPrompt";
import { OpenLink } from "../../components/op/OpenLink";
import type { Operation } from "../../hooks/useOperation";

interface Props {
  command: string;
  /** Cómo se llama la cuenta para el usuario (correo o comando). */
  who: string;
  op: Operation;
  onStart: () => void;
}

function Progress({ who, op }: { who: string; op: Operation }) {
  const bridge = useBridge();
  const { state } = op;
  return (
    <div className="stack">
      {!state.input && (
        <div className="progress" role="status">
          <LoaderCircle className="spin" size={18} aria-hidden="true" />
          <span>{state.cancelling ? "Cancelando…" : `Esperando al navegador… aprueba el acceso con la cuenta ${who}.`}</span>
          <button type="button" className="btn" disabled={state.cancelling} onClick={op.cancel}>Cancelar</button>
        </div>
      )}
      {state.openUrl && <OpenLink url={state.openUrl} onOpen={bridge.openURL} />}
      {state.input && <InputPrompt key={state.input.inputId} input={state.input} onSubmit={op.input} />}
    </div>
  );
}

/** Crear la llave sin terminal (StartTokenSetup). EXPERIMENTAL: la llave nunca llega a la pantalla. */
export function AutoKey({ command, who, op, onStart }: Props) {
  const { phase, canceled, result } = op.state;
  const busy = phase === "starting" || phase === "running";
  const failed = phase === "error" && !canceled;
  return (
    <section className="stack" aria-label="Método automático">
      <p>
        copysse ejecuta <code>{command}</code> por ti: se abre el navegador, tú apruebas el acceso y la llave
        se guarda sola. No la verás ni tendrás que copiarla.
      </p>
      {busy ? <Progress who={who} op={op} /> : (
        <>
          {failed && <div className="note note-warn" role="alert"><LineList lines={result} /></div>}
          <div className="actions actions-start">
            <button type="button" className="btn btn-primary" onClick={onStart}>
              {failed ? "Volver a intentarlo" : "Crear la llave automáticamente"}
            </button>
            <ExperimentalBadge title="Método nuevo: si falla, puedes hacerlo a mano" />
          </div>
        </>
      )}
    </section>
  );
}
