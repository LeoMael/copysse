import { useState } from "react";
import type { OpQuestion } from "../../hooks/opState";
import { cn } from "../../lib/cn";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { ConfirmDetails } from "./ConfirmDetails";
import { DialogFooter } from "../ui/dialog";
import { RiskCheck } from "./RiskCheck";

interface Props {
  question: OpQuestion;
  onAnswer: (yes: boolean) => void;
}

/**
 * Pregunta de confirmación. Con `danger`, el "sí" es un botón rojo que solo se activa tras marcar
 * "Entiendo el riesgo". El foco empieza en "No"; Enter y Escape nunca confirman (lo impide el diálogo).
 */
export function ConfirmPrompt({ question, onAnswer }: Props) {
  const [understood, setUnderstood] = useState(false);
  const { danger } = question;
  return (
    <section className="flex flex-col gap-3" aria-label={danger ? "Acción con riesgo" : "Pregunta"}>
      <div className={cn("rounded-lg border px-4 py-3", danger ? "border-danger/30 bg-danger-soft" : "border-primary/25 bg-primary-soft/40")}>
        {danger && <p className="mb-1.5 text-xs font-semibold uppercase tracking-[0.04em] text-danger">Acción con riesgo</p>}
        <LineList lines={[question.question]} className="[&_span]:font-medium" />
      </div>
      <ConfirmDetails question={question} />
      {danger && <RiskCheck checked={understood} onChange={setUnderstood} />}
      <DialogFooter>
        <Button autoFocus data-autofocus onClick={() => onAnswer(false)}>No</Button>
        <Button variant={danger ? "danger" : "primary"} disabled={danger && !understood} onClick={() => onAnswer(true)}>
          {danger ? "Sí, continuar" : "Sí"}
        </Button>
      </DialogFooter>
    </section>
  );
}
