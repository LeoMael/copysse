import { useId, useState } from "react";
import type { OpChoice } from "../../hooks/opState";
import { ChoiceCard } from "../ChoiceCard";
import { LineList } from "../LineList";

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
  const group = useId();
  const focusId = recommended || choice.options[0]?.id;

  return (
    <section className="confirm" aria-label="Elección">
      <div id={questionId}><LineList lines={[choice.question]} /></div>
      <div className="choices choices-scroll" role="radiogroup" aria-labelledby={questionId}>
        {choice.options.map((o) => (
          <ChoiceCard key={o.id} name={group} value={o.id} checked={selected === o.id} onSelect={setSelected}
            title={o.label} recommended={o.recommended} autoFocus={o.id === focusId}>
            {o.detail || undefined}
          </ChoiceCard>
        ))}
      </div>
      <div className="actions">
        <button type="button" className="btn" onClick={onCancel}>Cancelar</button>
        <button type="button" className="btn btn-primary" disabled={!selected} onClick={() => onChoose(selected)}>Continuar</button>
      </div>
    </section>
  );
}
