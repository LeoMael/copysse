import { useState } from "react";
import { AccountPicker } from "../../components/account/AccountPicker";
import { FlowSection } from "../../components/flow/FlowSection";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { TargetSummary } from "./TargetSummary";

export type Target = "file" | "pick";

/** De dónde sale la cuenta: un archivo o una entrega de tu servidor. Cambia solo las palabras. */
export type Source = "file" | "delivery";

export const SOURCE_WORD: Record<Source, string> = { file: "el archivo", delivery: "la entrega" };

interface Props {
  n: number;
  target: Target;
  onTarget: (t: Target) => void;
  choice: AccountChoice;
  source?: Source;
}

/**
 * En qué cuenta se instala: por omisión «Según el archivo» (el backend elige y pregunta si hace falta),
 * plegado con su resumen; o una cuenta elegida aquí. Desde Gestión → Cuentas llega abierto con esa cuenta.
 */
export function TargetSection({ n, target, onTarget, choice, source = "file" }: Props) {
  const [open, setOpen] = useState(target === "pick");
  const word = SOURCE_WORD[source];
  return (
    <FlowSection n={n} title="En qué cuenta se instala" status="done" open={open} onToggle={() => setOpen((o) => !o)}
      summary={<TargetSummary target={target} choice={choice} source={source} />} description="Ya elegido lo habitual: no hace falta tocarlo.">
      <RadioGroup aria-label="En qué cuenta se instala" value={target} onValueChange={(v) => onTarget(v as Target)}>
        <RadioCard value="file" title={`Según ${word}`} recommended>
          La cuenta que dice {word} o, si aquí no existe, la principal. Si ya tiene una sesión, te preguntará si reemplazarla o agregarla como nueva.
        </RadioCard>
        <RadioCard value="pick" title="Elegir la cuenta" disabled={!choice.value}>
          {choice.value ? "Para instalarla en una cuenta concreta de este equipo." : "No hay cuentas que elegir en este equipo."}
        </RadioCard>
      </RadioGroup>
      {target === "pick" && choice.value && <AccountPicker groups={choice.groups} value={choice.value} onChange={choice.set} />}
    </FlowSection>
  );
}
