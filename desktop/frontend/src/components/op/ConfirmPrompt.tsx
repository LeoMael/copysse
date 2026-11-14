import { OctagonAlert } from "lucide-react";
import { useId, useState } from "react";
import type { OpQuestion } from "../../hooks/opState";
import { cn } from "../../lib/cn";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { Checkbox } from "../ui/checkbox";
import { DialogFooter } from "../ui/dialog";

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
  const riskId = useId();
  const { danger } = question;
  return (
    <section className="flex flex-col gap-4" aria-label="Pregunta">
      <div className={cn("rounded-lg border px-4 py-3", danger ? "border-danger/30 bg-danger-soft" : "border-border bg-surface-muted/60")}>
        {danger && <p className="mb-2 flex items-center gap-2 text-[13px] font-semibold text-danger"><OctagonAlert className="size-4" aria-hidden="true" />Acción con riesgo</p>}
        <LineList lines={[question.question]} />
      </div>
      {danger && (
        <div className="flex items-center gap-2.5">
          <Checkbox id={riskId} checked={understood} onCheckedChange={(v) => setUnderstood(v === true)} />
          <label htmlFor={riskId} className="text-sm font-medium">Entiendo el riesgo</label>
        </div>
      )}
      <DialogFooter>
        <Button autoFocus data-autofocus onClick={() => onAnswer(false)}>No</Button>
        <Button variant={danger ? "danger" : "primary"} disabled={danger && !understood} onClick={() => onAnswer(true)}>
          {danger ? "Sí, continuar" : "Sí"}
        </Button>
      </DialogFooter>
    </section>
  );
}
