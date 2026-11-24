import { useId, type ReactNode } from "react";
import { cn } from "../../lib/cn";
import { Checkbox } from "../ui/checkbox";
import { Hint } from "../ui/input";

interface Props {
  label: ReactNode;
  checked: boolean;
  onChange: (v: boolean) => void;
  hint?: ReactNode;
  disabled?: boolean;
}

export function CheckField({ label, checked, onChange, hint, disabled }: Props) {
  const id = useId();
  return (
    <div className="flex items-start gap-2.5">
      <Checkbox id={id} checked={checked} disabled={disabled} className="mt-0.5" aria-describedby={hint ? `${id}-h` : undefined}
        onCheckedChange={(v) => onChange(v === true)} />
      <div className="flex flex-col">
        <label htmlFor={id} className={cn("text-sm font-medium leading-5", disabled && "text-muted-foreground")}>{label}</label>
        {hint && <Hint id={`${id}-h`}>{hint}</Hint>}
      </div>
    </div>
  );
}
