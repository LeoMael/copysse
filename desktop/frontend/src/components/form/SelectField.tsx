import { useId } from "react";
import { cn } from "../../lib/cn";
import { Label } from "../ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "../ui/select";

export interface Option {
  value: string;
  label: string;
  hint?: string;
  disabled?: boolean;
}

interface Props {
  label: string;
  value: string;
  onChange: (v: string) => void;
  options: Option[];
  disabled?: boolean;
  hideLabel?: boolean;
  className?: string;
}

/** Desplegable accesible (Radix Select). Los valores vacíos no se admiten: usa un id como "__default". */
export function SelectField({ label, value, onChange, options, disabled, hideLabel, className }: Props) {
  const id = useId();
  return (
    <div className={cn("flex flex-col gap-1.5", className)}>
      <Label id={`${id}-l`} className={hideLabel ? "sr-only" : undefined}>{label}</Label>
      <Select value={value} onValueChange={onChange} disabled={disabled}>
        <SelectTrigger aria-labelledby={`${id}-l`}><SelectValue /></SelectTrigger>
        <SelectContent>
          {options.map((o) => <SelectItem key={o.value} value={o.value} disabled={o.disabled} hint={o.hint}>{o.label}</SelectItem>)}
        </SelectContent>
      </Select>
    </div>
  );
}
