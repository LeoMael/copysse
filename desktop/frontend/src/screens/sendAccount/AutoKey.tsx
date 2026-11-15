import { LoaderCircle, Sparkles } from "lucide-react";
import { useBridge } from "../../bridge/context";
import { Callout } from "../../components/Callout";
import { ExperimentalBadge } from "../../components/ExperimentalBadge";
import { LineList } from "../../components/LineList";
import { InputPrompt } from "../../components/op/InputPrompt";
import { OpenLink } from "../../components/op/OpenLink";
import { Button } from "../../components/ui/button";
import type { Operation } from "../../hooks/useOperation";

interface Props {
  command: string;
  /** Cómo se llama la cuenta para el usuario (correo o comando). */
  who: string;
  op: Operation;
  onStart: () => void;
}

function Waiting({ who, op }: { who: string; op: Operation }) {
  const bridge = useBridge();
  const { state } = op;
  return (
    <div className="flex flex-col gap-3">
      {!state.input && (
        <div className="flex items-center gap-3 rounded-lg border border-border bg-surface-muted/60 px-4 py-3" role="status">
          <LoaderCircle className="size-4 animate-spin text-primary" aria-hidden="true" />
          <span className="flex-1 text-sm">{state.cancelling ? "Cancelando…" : `Esperando al navegador… autoriza el acceso con la cuenta ${who}.`}</span>
          <Button size="sm" disabled={state.cancelling} onClick={op.cancel}>Cancelar</Button>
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
    <section className="flex flex-col gap-3" aria-label="Método automático">
      <p className="text-[13px] text-muted-foreground">
        copysse ejecuta <code className="text-foreground">{command}</code> por ti: autorizas en el navegador de este equipo y la llave
        se guarda sola. No la verás ni tendrás que copiarla.
      </p>
      {busy ? <Waiting who={who} op={op} /> : (
        <>
          {failed && <Callout tone="warn" role="alert" plain><LineList lines={result} /></Callout>}
          <div className="flex items-center gap-2">
            <Button onClick={onStart}><Sparkles aria-hidden="true" /> {failed ? "Volver a intentarlo" : "Crear la llave automáticamente"}</Button>
            <ExperimentalBadge title="Método nuevo: si falla, puedes hacerlo a mano" />
          </div>
        </>
      )}
    </section>
  );
}
