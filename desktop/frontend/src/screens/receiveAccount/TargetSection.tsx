import { useState } from "react";
import { AccountPicker } from "../../components/account/AccountPicker";
import { FlowSection } from "../../components/flow/FlowSection";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { TargetSummary } from "./TargetSummary";

export type Target = "file" | "pick";

interface Props {
  n: number;
  target: Target;
  onTarget: (t: Target) => void;
  choice: AccountChoice;
}

/**
 * En qué cuenta se instala: por omisión «Según el archivo» (el backend elige y pregunta si hace falta),
 * plegado con su resumen; o una cuenta elegida aquí. Desde Mis cuentas llega abierto con esa cuenta.
 */
export function TargetSection({ n, target, onTarget, choice }: Props) {
  const [open, setOpen] = useState(target === "pick");
  return (
    <FlowSection n={n} title="En qué cuenta se instala" status="done" open={open} onToggle={() => setOpen((o) => !o)}
      summary={<TargetSummary target={target} choice={choice} />} description="Ya elegido lo habitual: no hace falta tocarlo.">
      <RadioGroup aria-label="En qué cuenta se instala" value={target} onValueChange={(v) => onTarget(v as Target)}>
        <RadioCard value="file" title="Según el archivo" recommended>
          La cuenta que dice el archivo o, si aquí no existe, la principal. Si ya tiene una sesión, te preguntará si reemplazarla o agregarla como nueva.
        </RadioCard>
        <RadioCard value="pick" title="Elegir la cuenta" disabled={!choice.value}>
          {choice.value ? "Para instalarla en una cuenta concreta de este equipo." : "No hay cuentas que elegir en este equipo."}
        </RadioCard>
      </RadioGroup>
      {target === "pick" && choice.value && <AccountPicker groups={choice.groups} value={choice.value} onChange={choice.set} />}
    </FlowSection>
  );
}
