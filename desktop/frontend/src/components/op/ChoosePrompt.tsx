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
 * preseleccionada y con el foco. Solo "Continuar" elige; Enter y Escape nunca lo hacen. Los ids son
 * opacos: se devuelven tal cual, nunca se interpretan. Con muchas opciones se desplaza el cuerpo del
 * diálogo; el pie con «Continuar» queda fijo abajo.
 */
export function ChoosePrompt({ choice, onChoose, onCancel }: Props) {
  const recommended = choice.options.find((o) => o.recommended)?.id ?? "";
  const [selected, setSelected] = useState(recommended);
  const questionId = useId();
  const focusId = recommended || choice.options[0]?.id;
  const label = choice.options.find((o) => o.id === selected)?.label;
  return (
    <section className="flex flex-col gap-3" aria-label="Elección">
      <div id={questionId} className="rounded-lg border border-border bg-surface-muted/60 px-4 py-3">
        <LineList lines={[choice.question]} className="[&_span]:font-medium" />
      </div>
      <RadioGroup value={selected} onValueChange={setSelected} aria-labelledby={questionId}>
        {choice.options.map((o) => (
          <RadioCard key={o.id} value={o.id} title={o.label} recommended={o.recommended} autoFocus={o.id === focusId}>
            {o.detail || undefined}
          </RadioCard>
        ))}
      </RadioGroup>
      <DialogFooter>
        <span className="mr-auto min-w-0 truncate text-xs text-muted-foreground" aria-live="polite">{label ? `Elegido: ${label}` : "Elige una opción."}</span>
        <Button onClick={onCancel}>Cancelar</Button>
        <Button variant="primary" disabled={!selected} onClick={() => onChoose(selected)}>Continuar</Button>
      </DialogFooter>
    </section>
  );
}
