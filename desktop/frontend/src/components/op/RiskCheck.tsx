import { useId } from "react";
import { Checkbox } from "../ui/checkbox";

/** «Entiendo el riesgo»: sin marcarla, el botón rojo no se activa. */
export function RiskCheck({ checked, onChange }: { checked: boolean; onChange: (v: boolean) => void }) {
  const id = useId();
  return (
    <div className="flex items-center gap-2.5 rounded-lg border border-danger/25 px-4 py-3">
      <Checkbox id={id} checked={checked} onCheckedChange={(v) => onChange(v === true)} />
      <label htmlFor={id} className="text-sm font-medium">Entiendo el riesgo</label>
      <span className="ml-auto text-xs text-muted-foreground">Necesario para continuar</span>
    </div>
  );
}
