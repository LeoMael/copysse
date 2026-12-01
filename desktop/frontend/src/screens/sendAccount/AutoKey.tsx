import { Sparkles } from "lucide-react";
import { Callout } from "../../components/Callout";
import { ExperimentalBadge } from "../../components/ExperimentalBadge";
import { LineList } from "../../components/LineList";
import { Button } from "../../components/ui/button";
import type { Operation } from "../../hooks/useOperation";
import { AutoKeyWaiting } from "./AutoKeyWaiting";

interface Props {
  command: string;
  /** Cómo se llama la cuenta para el usuario (correo o comando). */
  who: string;
  op: Operation;
  onStart: () => void;
}

/** Crear la llave sin terminal (StartTokenSetup). EXPERIMENTAL: la llave nunca llega a la pantalla. */
export function AutoKey({ command, who, op, onStart }: Props) {
  const { phase, canceled, result } = op.state;
  const busy = phase === "starting" || phase === "running";
  const failed = phase === "error" && !canceled;
  return (
    <section className="flex flex-col gap-3" aria-label="Método automático">
      <p className="text-[0.8125rem] text-muted-foreground">
        copysse ejecuta <code className="text-foreground">{command}</code> por ti: autorizas en el navegador de este equipo y la llave
        se guarda sola. No la verás ni tendrás que copiarla.
      </p>
      {busy ? <AutoKeyWaiting who={who} op={op} /> : (
        <>
          {failed && <Callout tone="warn" role="alert" plain><LineList lines={result} /></Callout>}
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="primary" onClick={onStart}><Sparkles aria-hidden="true" /> {failed ? "Volver a intentarlo" : "Crear la llave automáticamente"}</Button>
            <ExperimentalBadge title="Método nuevo: si falla, puedes hacerlo a mano" />
          </div>
        </>
      )}
    </section>
  );
}
