import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";
import { RadioCard, RadioGroup } from "../ui/radio-group";

export interface ChoiceItem<Id extends string> {
  id: Id;
  label: string;
  icon: LucideIcon;
  description?: ReactNode;
  recommended?: boolean;
  /** No se puede elegir: la descripción dice por qué. */
  disabled?: boolean;
}

interface Props<Id extends string> {
  label: string;
  value: Id;
  items: ChoiceItem<Id>[];
  onChange: (id: Id) => void;
}

/** Elegir una de unas pocas opciones grandes, en fila (una debajo de otra si no caben). */
export function ChoiceRow<Id extends string>({ label, value, items, onChange }: Props<Id>) {
  return (
    <div className="@container"><RadioGroup aria-label={label} value={value} onValueChange={(v) => onChange(v as Id)} className="@lg:grid-cols-3">
      {items.map(({ id, label: title, icon: Icon, description, recommended, disabled }) => (
        <RadioCard key={id} value={id} title={title} icon={<Icon aria-hidden="true" />} recommended={recommended} disabled={disabled} className="h-full">
          {description}
        </RadioCard>
      ))}
    </RadioGroup></div>
  );
}
