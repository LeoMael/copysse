import { useId, useState } from "react";
import type { OpChoice } from "../../hooks/opState";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { DialogFooter } from "../ui/dialog";
import { RadioCard, RadioGroup } from "../ui/radio-group";

interface Props {
  choice: OpChoice;
  onChoose: (optionId: string) => void;
  onCancel: () => void;
}

/**
 * Elección entre varias opciones (op:choose): tarjetas de tipo radio con la recomendada
 * preseleccionada. Solo "Continuar" elige; Enter y Escape nunca lo hacen. Los ids son opacos: se
 * devuelven tal cual, nunca se interpretan. Con muchas opciones la lista se desplaza.
 */
export function ChoosePrompt({ choice, onChoose, onCancel }: Props) {
  const recommended = choice.options.find((o) => o.recommended)?.id ?? "";
  const [selected, setSelected] = useState(recommended);
  const questionId = useId();
  const focusId = recommended || choice.options[0]?.id;
  return (
    <section className="flex flex-col gap-4" aria-label="Elección">
      <div id={questionId}><LineList lines={[choice.question]} /></div>
      <RadioGroup value={selected} onValueChange={setSelected} aria-labelledby={questionId} data-scroll="choices"
        className="choices-scroll -mx-1 max-h-[min(52vh,420px)] overflow-y-auto px-1 py-0.5">
        {choice.options.map((o) => (
          <RadioCard key={o.id} value={o.id} title={o.label} recommended={o.recommended} autoFocus={o.id === focusId}>
            {o.detail || undefined}
          </RadioCard>
        ))}
      </RadioGroup>
      <DialogFooter>
        <Button onClick={onCancel}>Cancelar</Button>
        <Button variant="primary" disabled={!selected} onClick={() => onChoose(selected)}>Continuar</Button>
      </DialogFooter>
    </section>
  );
}
