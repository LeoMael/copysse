import { useState, type RefObject } from "react";
import { PasswordField } from "../form/PasswordField";
import { LengthMeter } from "./LengthMeter";
import { MatchNote } from "./MatchNote";
import { EMPTY_PASSPHRASE, readPassphrase, type PassphraseState } from "./passphrase";

interface Props {
  first: RefObject<HTMLInputElement | null>;
  second: RefObject<HTMLInputElement | null>;
  /** Cada vez que cambia algo: longitud y coincidencia (nunca el texto). */
  onChange?: (s: PassphraseState) => void;
}

/**
 * Frase de paso dos veces, con medidor de longitud y aviso de si coinciden. Los valores viven solo en los
 * campos (no controlados): aquí solo se compara al vuelo y se guarda la longitud y un sí/no.
 */
export function PassphrasePair({ first, second, onChange }: Props) {
  const [state, setState] = useState<PassphraseState>(EMPTY_PASSPHRASE);
  const update = () => {
    const next = readPassphrase(first.current, second.current);
    setState(next);
    onChange?.(next);
  };
  return (
    <div className="flex flex-col gap-3">
      <div className="grid items-start gap-4 sm:grid-cols-2">
        <div className="flex flex-col gap-1.5">
          <PasswordField label="Frase de paso" inputRef={first} onLength={update} placeholder="Mínimo 12 caracteres" />
          <LengthMeter length={state.length} />
        </div>
        <div className="flex flex-col gap-1.5">
          <PasswordField label="Repite la frase de paso" inputRef={second} onLength={update} />
          <MatchNote state={state} />
        </div>
      </div>
      <p className="text-xs text-muted-foreground">
        Invéntala y apúntala aparte: el otro equipo la pedirá para abrir el archivo. copysse no la guarda en ningún sitio.
      </p>
    </div>
  );
}
