import { LoaderCircle } from "lucide-react";
import type { ReactNode } from "react";
import { useBridge } from "../../bridge/context";
import type { Operation } from "../../hooks/useOperation";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { Dialog, DialogContent } from "../ui/dialog";
import { ChoosePrompt } from "./ChoosePrompt";
import { ConfirmPrompt } from "./ConfirmPrompt";
import { InputPrompt } from "./InputPrompt";
import { OpenLink } from "./OpenLink";
import { OpResult } from "./OpResult";

interface Props {
  title: string;
  op: Operation;
  /** Se llama al cerrar tras terminar. */
  onClosed?: () => void;
  /** El éxito lo enseña la pantalla: el diálogo se cierra solo. */
  inlineDone?: boolean;
  /** Explicación en lenguaje llano si la operación falla (no si se cancela). */
  errorHint?: ReactNode;
  /** El fallo (no la cancelación) lo enseña la pantalla, junto al campo: el diálogo se cierra solo. */
  inlineError?: boolean;
}

function Working({ cancelling, onCancel }: { cancelling: boolean; onCancel: () => void }) {
  return (
    <div className="flex items-center gap-3 rounded-lg border border-border bg-surface-muted/60 px-4 py-3" role="status">
      <LoaderCircle className="size-4 animate-spin text-primary" aria-hidden="true" />
      <span className="flex-1 text-sm">{cancelling ? "Cancelando…" : "Trabajando…"}</span>
      <Button size="sm" disabled={cancelling} onClick={onCancel}>Cancelar</Button>
    </div>
  );
}

/** Diálogo modal de una operación larga: plan, preguntas, progreso y resultado. */
export function OpDialog({ title, op, onClosed, inlineDone = false, errorHint, inlineError = false }: Props) {
  const bridge = useBridge();
  const { state } = op;
  if (state.phase === "idle" || (inlineDone && state.phase === "done")) return null;
  if (inlineError && state.phase === "error" && !state.canceled) return null;
  const finished = state.phase === "done" || state.phase === "error";
  const close = () => { op.reset(); onClosed?.(); };
  const onEscape = () => {
    if (finished) close();
    else if (state.question) op.answer(false);
    else op.cancel(); // también con una elección pendiente: Escape nunca elige
  };
  const asking = state.question !== null || state.choice !== null;
  return (
    <Dialog open>
      <DialogContent title={title} onEscape={onEscape} blockEnter={asking} size={state.choice ? "lg" : "md"}>
        {state.review.length > 0 && (
          <section aria-label="Plan" className="flex flex-col gap-2">
            <h3 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Plan</h3>
            <LineList lines={state.review} />
          </section>
        )}
        {state.question && <ConfirmPrompt key={state.question.confirmId} question={state.question} onAnswer={op.answer} />}
        {state.choice && <ChoosePrompt key={state.choice.chooseId} choice={state.choice} onChoose={op.choose} onCancel={op.cancel} />}
        {!finished && state.openUrl && <OpenLink url={state.openUrl} onOpen={bridge.openURL} />}
        {state.input && <InputPrompt key={state.input.inputId} input={state.input} onSubmit={op.input} />}
        {!finished && !asking && !state.input && <Working cancelling={state.cancelling} onCancel={op.cancel} />}
        {finished && <OpResult state={state} onClose={close} hint={state.phase === "error" && !state.canceled ? errorHint : undefined} />}
      </DialogContent>
    </Dialog>
  );
}
