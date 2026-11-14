import { useId, type ReactNode, type Ref } from "react";

interface TextProps {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  disabled?: boolean;
  type?: "text" | "search";
  children?: ReactNode;
}

export function TextField({ label, value, onChange, placeholder, disabled, type = "text", children }: TextProps) {
  const id = useId();
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <div className="field-row">
        <input id={id} type={type} value={value} placeholder={placeholder} disabled={disabled} spellCheck={false}
          onChange={(e) => onChange(e.target.value)} />
        {children}
      </div>
    </div>
  );
}

interface CheckProps {
  label: string;
  checked: boolean;
  onChange: (v: boolean) => void;
  hint?: string;
  disabled?: boolean;
}

export function CheckField({ label, checked, onChange, hint, disabled }: CheckProps) {
  const id = useId();
  const hintId = `${id}-hint`;
  return (
    <div className="check-field">
      <label className="check" htmlFor={id}>
        <input id={id} type="checkbox" checked={checked} disabled={disabled} aria-describedby={hint ? hintId : undefined}
          onChange={(e) => onChange(e.target.checked)} />
        {label}
      </label>
      {hint && <p id={hintId} className="hint">{hint}</p>}
    </div>
  );
}

interface PasswordProps {
  label: string;
  inputRef: Ref<HTMLInputElement>;
  hint?: string;
  /** Recibe solo la LONGITUD (para el medidor); el valor nunca sale del DOM. */
  onLength?: (n: number) => void;
}

/**
 * Campo de secreto NO controlado: el valor vive solo en el DOM, nunca en el estado de React.
 * Quien lo usa lo lee al enviar y lo borra enseguida (ver lib/secret.ts).
 */
export function PasswordField({ label, inputRef, hint, onLength }: PasswordProps) {
  const id = useId();
  const hintId = `${id}-hint`;
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <input id={id} ref={inputRef} type="password" autoComplete="off" spellCheck={false} defaultValue=""
        aria-describedby={hint ? hintId : undefined} onInput={(e) => onLength?.(e.currentTarget.value.length)} />
      {hint && <p id={hintId} className="hint">{hint}</p>}
    </div>
  );
}

interface SelectProps {
  label: string;
  value: string;
  onChange: (v: string) => void;
  options: { value: string; label: string; disabled?: boolean }[];
  disabled?: boolean;
}

export function SelectField({ label, value, onChange, options, disabled }: SelectProps) {
  const id = useId();
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <select id={id} value={value} disabled={disabled} onChange={(e) => onChange(e.target.value)}>
        {options.map((o) => (
          <option key={o.value} value={o.value} disabled={o.disabled}>
            {o.label}
          </option>
        ))}
      </select>
    </div>
  );
}
