import { LoaderCircle } from "lucide-react";
import type { ReactNode } from "react";
import type { Operation } from "../../hooks/useOperation";
import { LineList } from "../LineList";
import { Modal } from "../Modal";
import { useBridge } from "../../bridge/context";
import { ChoosePrompt } from "./ChoosePrompt";
import { ConfirmPrompt } from "./ConfirmPrompt";
import { InputPrompt } from "./InputPrompt";
import { OpenLink } from "./OpenLink";
import { OpResult } from "./OpResult";

interface Props {
  title: string;
  op: Operation;
  /** Se llama al cerrar tras terminar (p. ej., para recargar datos). */
  onClosed?: () => void;
  /** El éxito lo enseña la pantalla (paso "Listo" del asistente): el diálogo se cierra solo. */
  inlineDone?: boolean;
  /** Explicación en lenguaje llano si la operación falla (no si se cancela). */
  errorHint?: ReactNode;
}

function Progress({ cancelling, onCancel }: { cancelling: boolean; onCancel: () => void }) {
  return (
    <div className="progress" role="status">
      <LoaderCircle className="spin" size={18} aria-hidden="true" />
      <span>{cancelling ? "Cancelando…" : "Trabajando…"}</span>
      <button type="button" className="btn" disabled={cancelling} onClick={onCancel}>
        Cancelar
      </button>
    </div>
  );
}

/** Diálogo modal de una operación larga: plan, preguntas, progreso y resultado. */
export function OpDialog({ title, op, onClosed, inlineDone = false, errorHint }: Props) {
  const bridge = useBridge();
  const { state } = op;
  if (state.phase === "idle" || (inlineDone && state.phase === "done")) return null;
  const finished = state.phase === "done" || state.phase === "error";
  const close = () => {
    op.reset();
    onClosed?.();
  };
  const onEscape = () => {
    if (finished) close();
    else if (state.question) op.answer(false);
    else op.cancel(); // también con una elección pendiente: Escape nunca elige
  };

  return (
    <Modal title={title} onEscape={onEscape} blockEnter={state.question !== null || state.choice !== null}>
      {state.review.length > 0 && (
        <section aria-label="Plan">
          <h3>Plan</h3>
          <LineList lines={state.review} />
        </section>
      )}
      {state.question && <ConfirmPrompt key={state.question.confirmId} question={state.question} onAnswer={op.answer} />}
      {state.choice && <ChoosePrompt key={state.choice.chooseId} choice={state.choice} onChoose={op.choose} onCancel={op.cancel} />}
      {!finished && state.openUrl && <OpenLink url={state.openUrl} onOpen={bridge.openURL} />}
      {state.input && <InputPrompt key={state.input.inputId} input={state.input} onSubmit={op.input} />}
      {!finished && !state.question && !state.choice && !state.input && <Progress cancelling={state.cancelling} onCancel={op.cancel} />}
      {finished && <OpResult state={state} onClose={close} />}
      {state.phase === "error" && !state.canceled && errorHint && <div className="note note-warn">{errorHint}</div>}
    </Modal>
  );
}
