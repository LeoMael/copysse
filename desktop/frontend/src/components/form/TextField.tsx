import { useId, type ReactNode } from "react";
import { cn } from "../../lib/cn";
import { Hint, Input, Label } from "../ui/input";

interface Props {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  disabled?: boolean;
  type?: "text" | "search";
  hint?: ReactNode;
  /** Etiqueta solo para lectores de pantalla (p. ej., un buscador con icono). */
  hideLabel?: boolean;
  className?: string;
  /** Icono dentro del campo, a la izquierda (decorativo). */
  icon?: ReactNode;
  children?: ReactNode;
}

export function TextField({ label, value, onChange, placeholder, disabled, type = "text", hint, hideLabel, className, icon, children }: Props) {
  const id = useId();
  return (
    <div className={cn("flex flex-col gap-1.5", className)}>
      <Label htmlFor={id} className={hideLabel ? "sr-only" : undefined}>{label}</Label>
      <div className="flex gap-2">
        <div className="relative min-w-0 flex-1">
          {icon && <span className="pointer-events-none absolute inset-y-0 left-3 flex items-center text-muted-foreground [&_svg]:size-4" aria-hidden="true">{icon}</span>}
          <Input id={id} type={type} value={value} placeholder={placeholder} disabled={disabled} spellCheck={false} className={icon ? "pl-9" : undefined}
            aria-describedby={hint ? `${id}-h` : undefined} onChange={(e) => onChange(e.target.value)} />
        </div>
        {children}
      </div>
      {hint && <Hint id={`${id}-h`}>{hint}</Hint>}
    </div>
  );
}
