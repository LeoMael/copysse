import { useState, type RefObject } from "react";
import { cn } from "../lib/cn";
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
    <div className="grid gap-4 sm:grid-cols-2">
      <div className="flex flex-col gap-1.5">
        <PasswordField label="Frase de paso" inputRef={first} onLength={setLen} placeholder="Mínimo 12 caracteres" />
        <div className="h-1 overflow-hidden rounded-full bg-surface-muted" role="meter" aria-label="Longitud de la frase de paso"
          aria-valuemin={0} aria-valuemax={MIN_PASSPHRASE} aria-valuenow={Math.min(len, MIN_PASSPHRASE)}>
          <div className={cn("h-full rounded-full transition-[width] duration-150", ok ? "bg-success" : "bg-warning")} style={{ width: `${pct}%` }} />
        </div>
        <p className="text-xs text-muted-foreground" aria-live="polite">
          {ok ? "Longitud suficiente." : `${len} de ${MIN_PASSPHRASE} caracteres como mínimo.`}
        </p>
      </div>
      <PasswordField label="Repite la frase de paso" inputRef={second} />
      <p className="text-xs text-muted-foreground sm:col-span-2">Invéntala y apúntala aparte: la pedirá el otro equipo para abrir el archivo.</p>
    </div>
  );
}
