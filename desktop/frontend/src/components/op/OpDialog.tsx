import type { ReactNode } from "react";
import { useBridge } from "../../bridge/context";
import type { Operation } from "../../hooks/useOperation";
import { Dialog, DialogContent } from "../ui/dialog";
import { ChoosePrompt } from "./ChoosePrompt";
import { ConfirmPrompt } from "./ConfirmPrompt";
import { InputPrompt } from "./InputPrompt";
import { OpenLink } from "./OpenLink";
import { OpResult } from "./OpResult";
import { OpStateIcon, opTone } from "./OpStateIcon";
import { PlanSection } from "./PlanSection";
import { Working } from "./Working";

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

/**
 * Diálogo modal de una operación larga: lo que va a pasar, la pregunta (con su foco inicial), el progreso y
 * el resultado. Escape nunca confirma ni elige: responde «No», cancela o cierra lo terminado.
 */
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
  const tone = opTone(state);
  return (
    <Dialog open>
      <DialogContent title={title} icon={tone ? <OpStateIcon tone={tone} /> : undefined} onEscape={onEscape} blockEnter={asking} size={state.choice ? "lg" : "md"}>
        <PlanSection lines={state.review} />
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
