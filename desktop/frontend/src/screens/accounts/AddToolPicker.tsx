import { Check } from "lucide-react";
import type { Tool } from "../../bridge/types";
import { ToolLabel } from "../../components/tool/ToolLabel";
import { cn } from "../../lib/cn";

interface Props {
  tools: Tool[];
  value: string;
  onChange: (id: string) => void;
}

/** De qué herramienta son las cuentas nuevas: una opción por herramienta, con su icono. */
export function AddToolPicker({ tools, value, onChange }: Props) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-[0.8125rem] font-medium">Herramienta</p>
      <div className="flex flex-wrap gap-2" role="radiogroup" aria-label="Herramienta para la nueva cuenta">
        {tools.map((t) => {
          const selected = t.id === value;
          return (
            <label key={t.id} className={cn(
              "inline-flex h-9 cursor-pointer items-center gap-2 rounded-md border px-3 text-sm font-medium transition-colors",
              "has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-ring",
              selected ? "border-primary bg-primary-soft text-primary-soft-foreground ring-1 ring-primary" : "border-input bg-surface hover:bg-surface-muted",
            )}>
              <input type="radio" name="add-account-tool" value={t.id} checked={selected} onChange={() => onChange(t.id)} className="sr-only" />
              <ToolLabel tool={t} />
              {selected && <Check className="size-3.5 text-primary" aria-hidden="true" />}
            </label>
          );
        })}
      </div>
    </div>
  );
}
