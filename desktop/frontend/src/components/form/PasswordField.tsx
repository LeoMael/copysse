import { useId, type ReactNode, type Ref } from "react";
import { Hint, Input, Label } from "../ui/input";

interface Props {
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
export function PasswordField({ label, inputRef, hint, placeholder, autoFocus, onLength }: Props) {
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
