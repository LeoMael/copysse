import { useId, type ReactNode } from "react";

interface Props {
  name: string;
  value: string;
  checked: boolean;
  onSelect: (value: string) => void;
  title: string;
  recommended?: boolean;
  tone?: "warn";
  disabled?: boolean;
  children?: ReactNode;
}

/** Opción grande de tipo radio: título, explicación y, si toca, "Recomendado" o aviso amarillo. */
export function ChoiceCard({ name, value, checked, onSelect, title, recommended, tone, disabled, children }: Props) {
  const id = useId();
  const cls = ["choice", checked && "choice-checked", tone === "warn" && "choice-warn", disabled && "choice-disabled"].filter(Boolean).join(" ");
  return (
    <label className={cls} htmlFor={id}>
      <input id={id} type="radio" name={name} value={value} checked={checked} disabled={disabled} onChange={() => onSelect(value)} />
      <span className="choice-body">
        <span className="choice-title">
          {title}
          {recommended && <span className="badge badge-accent">Recomendado</span>}
        </span>
        {children && <span className="choice-desc">{children}</span>}
      </span>
    </label>
  );
}
