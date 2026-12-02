import { useId } from "react";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import type { SettingOption } from "./settingsOptions";

interface Props<T extends string> {
  title: string;
  description: string;
  value: T;
  options: SettingOption<T>[];
  onChange: (value: T) => void;
}

/**
 * Un ajuste: a la izquierda qué es y, a la derecha, sus opciones como tarjetas (en tres columnas para que las de cada
 * ajuste queden alineadas). En una ventana estrecha, una cosa debajo de otra.
 */
export function SettingRow<T extends string>({ title, description, value, options, onChange }: Props<T>) {
  const id = useId();
  return (
    <div className="grid gap-3 border-t border-border py-5 @min-[52rem]/page:grid-cols-[minmax(14rem,1fr)_minmax(0,2.6fr)] @min-[52rem]/page:gap-8">
      <div className="flex min-w-0 flex-col gap-0.5">
        <h3 id={`${id}-t`} className="text-sm font-semibold leading-6">{title}</h3>
        <p className="max-w-[48ch] text-[0.8125rem] text-muted-foreground">{description}</p>
      </div>
      <div className="@container min-w-0">
        <RadioGroup aria-labelledby={`${id}-t`} value={value} onValueChange={(v) => onChange(v as T)} className="@lg:grid-cols-3">
          {options.map((o) => (
            <RadioCard key={o.value} value={o.value} title={o.label} icon={<o.icon aria-hidden="true" />} className="h-full">
              {o.description}
            </RadioCard>
          ))}
        </RadioGroup>
      </div>
    </div>
  );
}
