import { useId, useState } from "react";
import type { OpQuestion } from "../../hooks/opState";
import { LineList } from "../LineList";

interface Props {
  question: OpQuestion;
  onAnswer: (yes: boolean) => void;
}

/**
 * Pregunta de confirmación. Con `danger`, el "sí" es un botón rojo que solo se activa
 * tras marcar "Entiendo el riesgo". El foco empieza en "No".
 */
export function ConfirmPrompt({ question, onAnswer }: Props) {
  const [understood, setUnderstood] = useState(false);
  const riskId = useId();
  const { danger } = question;

  return (
    <section className={`confirm${danger ? " confirm-danger" : ""}`} aria-label="Pregunta">
      <LineList lines={[question.question]} />
      {danger && (
        <label className="check risk" htmlFor={riskId}>
          <input id={riskId} type="checkbox" checked={understood} onChange={(e) => setUnderstood(e.target.checked)} />
          Entiendo el riesgo
        </label>
      )}
      <div className="actions">
        <button type="button" className="btn" autoFocus data-autofocus onClick={() => onAnswer(false)}>
          No
        </button>
        <button
          type="button"
          className={danger ? "btn btn-danger" : "btn btn-primary"}
          disabled={danger && !understood}
          onClick={() => onAnswer(true)}
        >
          {danger ? "Sí, continuar" : "Sí"}
        </button>
      </div>
    </section>
  );
}
