import { useState, type RefObject } from "react";
import { PasswordField } from "./fields";

export const MIN_PASSPHRASE = 12;

interface Props {
  first: RefObject<HTMLInputElement | null>;
  second: RefObject<HTMLInputElement | null>;
}

/** Frase de paso dos veces, con medidor de longitud. Solo se guarda la longitud, nunca el texto. */
export function PassphrasePair({ first, second }: Props) {
  const [len, setLen] = useState(0);
  const pct = Math.min(100, Math.round((len / MIN_PASSPHRASE) * 100));
  const ok = len >= MIN_PASSPHRASE;
  return (
    <div className="passphrase">
      <PasswordField label="Frase de paso" inputRef={first} onLength={setLen}
        hint="Inventa una frase que recuerdes: la pedirá el otro equipo. Mínimo 12 caracteres." />
      <div className="meter" role="meter" aria-label="Longitud de la frase de paso" aria-valuemin={0} aria-valuemax={MIN_PASSPHRASE}
        aria-valuenow={Math.min(len, MIN_PASSPHRASE)}>
        <div className={`meter-bar${ok ? " meter-ok" : ""}`} style={{ width: `${pct}%` }} />
      </div>
      <p className="hint" aria-live="polite">
        {ok ? "Longitud suficiente." : `${len} de ${MIN_PASSPHRASE} caracteres como mínimo.`}
      </p>
      <PasswordField label="Repite la frase de paso" inputRef={second} />
    </div>
  );
}
