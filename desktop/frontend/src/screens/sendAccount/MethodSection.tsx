import { useState } from "react";
import type { AuthExportMode } from "../../bridge/types";
import { FlowSection } from "../../components/flow/FlowSection";
import { MethodChoice } from "./MethodChoice";
import { MethodSummary } from "./MethodSummary";
import type { Method } from "./sendForm";

interface Props {
  n: number;
  method: Method;
  onChange: (m: Method) => void;
  modes: AuthExportMode[];
}

/**
 * «Cómo llevarla»: con «Copiar mi sesión» ya elegido, plegado con su resumen; «Cambiar» enseña todas las
 * formas (las que requieren navegador, aparte).
 */
export function MethodSection({ n, method, onChange, modes }: Props) {
  const [open, setOpen] = useState(false);
  return (
    <FlowSection n={n} title="Cómo llevarla" status="done" open={open} onToggle={() => setOpen((o) => !o)}
      description="Elegido de antemano lo más sencillo. Las demás formas requieren navegador." summary={<MethodSummary method={method} />}>
      <MethodChoice method={method} onChange={onChange} modes={modes} />
    </FlowSection>
  );
}
