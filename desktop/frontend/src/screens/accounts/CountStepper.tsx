import { Minus, Plus } from "lucide-react";
import { Button } from "../../components/ui/button";

/** Cuántas cuentas nuevas se crean de una vez. */
export const MAX_ACCOUNTS = 10;

/** Elegir cuántas cuentas (1–MAX_ACCOUNTS) con «Una menos» y «Una más». */
export function CountStepper({ value, onChange }: { value: number; onChange: (n: number) => void }) {
  return (
    <div className="flex items-center gap-1 rounded-lg border border-border bg-surface p-0.5" role="group" aria-label="Cuántas cuentas">
      <Button size="icon" variant="ghost" aria-label="Una menos" disabled={value <= 1} onClick={() => onChange(value - 1)}><Minus aria-hidden="true" /></Button>
      <output className="w-8 text-center text-[0.9375rem] font-semibold tabular-nums" aria-live="polite">{value}</output>
      <Button size="icon" variant="ghost" aria-label="Una más" disabled={value >= MAX_ACCOUNTS} onClick={() => onChange(value + 1)}><Plus aria-hidden="true" /></Button>
    </div>
  );
}
