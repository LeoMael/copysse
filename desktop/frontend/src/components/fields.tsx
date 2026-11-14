import { useId, type ReactNode, type Ref } from "react";
import { cn } from "../lib/cn";
import { Checkbox } from "./ui/checkbox";
import { Hint, Input, Label } from "./ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "./ui/select";

interface TextProps {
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
  children?: ReactNode;
}

export function TextField({ label, value, onChange, placeholder, disabled, type = "text", hint, hideLabel, className, children }: TextProps) {
  const id = useId();
  return (
    <div className={cn("flex flex-col gap-1.5", className)}>
      <Label htmlFor={id} className={hideLabel ? "sr-only" : undefined}>{label}</Label>
      <div className="flex gap-2">
        <Input id={id} type={type} value={value} placeholder={placeholder} disabled={disabled} spellCheck={false}
          aria-describedby={hint ? `${id}-h` : undefined} onChange={(e) => onChange(e.target.value)} />
        {children}
      </div>
      {hint && <Hint id={`${id}-h`}>{hint}</Hint>}
    </div>
  );
}

interface CheckProps {
  label: ReactNode;
  checked: boolean;
  onChange: (v: boolean) => void;
  hint?: ReactNode;
  disabled?: boolean;
}

export function CheckField({ label, checked, onChange, hint, disabled }: CheckProps) {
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

interface PasswordProps {
  label: string;
  inputRef: Ref<HTMLInputElement>;
  hint?: ReactNode;
  placeholder?: string;
  autoFocus?: boolean;
  /** Recibe solo la LONGITUD (para el medidor); el valor nunca sale del DOM. */
  onLength?: (n: number) => void;
}

/**
 * Campo de secreto NO controlado: el valor vive solo en el DOM, nunca en el estado de React.
 * Quien lo usa lo lee al enviar y lo borra enseguida (ver lib/secret.ts).
 */
export function PasswordField({ label, inputRef, hint, placeholder, autoFocus, onLength }: PasswordProps) {
  const id = useId();
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <Input id={id} ref={inputRef} type="password" autoComplete="off" spellCheck={false} defaultValue="" placeholder={placeholder}
        autoFocus={autoFocus} aria-describedby={hint ? `${id}-h` : undefined} onInput={(e) => onLength?.(e.currentTarget.value.length)} />
      {hint && <Hint id={`${id}-h`}>{hint}</Hint>}
    </div>
  );
}

export interface Option {
  value: string;
  label: string;
  hint?: string;
  disabled?: boolean;
}

interface SelectProps {
  label: string;
  value: string;
  onChange: (v: string) => void;
  options: Option[];
  disabled?: boolean;
  hideLabel?: boolean;
  className?: string;
}

/** Desplegable accesible (Radix Select). Los valores vacíos no se admiten: usa un id como "__default". */
export function SelectField({ label, value, onChange, options, disabled, hideLabel, className }: SelectProps) {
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
