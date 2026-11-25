import { useRef, useState, type RefObject } from "react";
import { EMPTY_PASSPHRASE, MIN_PASSPHRASE, passphraseProblem, type PassphraseState } from "./passphrase";
import { takeSecret } from "../../lib/secret";

export interface PassphraseInput {
  p1: RefObject<HTMLInputElement | null>;
  p2: RefObject<HTMLInputElement | null>;
  /** Longitud y coincidencia de la frase (nunca el texto). */
  pass: PassphraseState;
  onPassphrase: (s: PassphraseState) => void;
  /** Por qué no se envió (frase corta o distinta); "" si nada. */
  error: string;
  /**
   * La frase, leída una sola vez de los campos, que se vacían. Si es corta o no coincide, null: el problema
   * se dice junto a los campos, lo escrito se queda y el foco va al campo que hay que corregir. `what` es
   * cómo se llama la frase en ese aviso («frase de entrega»).
   */
  take: (what?: string) => string | null;
}

/** Lee el secreto, vacía el campo y avisa al medidor (que vuelve a cero). */
function clear(ref: RefObject<HTMLInputElement | null>): string {
  const value = takeSecret(ref);
  ref.current?.dispatchEvent(new Event("input", { bubbles: true }));
  return value;
}

/** Una frase de paso nueva, escrita dos veces (PassphrasePair): su estado y cómo sacarla al enviar. */
export function usePassphrasePair(): PassphraseInput {
  const p1 = useRef<HTMLInputElement>(null);
  const p2 = useRef<HTMLInputElement>(null);
  const [pass, setPass] = useState<PassphraseState>(EMPTY_PASSPHRASE);
  const [error, setError] = useState("");
  const onPassphrase = (s: PassphraseState) => {
    setPass(s);
    if (error && !passphraseProblem(s)) setError("");
  };
  const take = (what?: string) => {
    const problem = passphraseProblem(pass, what);
    setError(problem);
    if (problem) {
      (pass.length >= MIN_PASSPHRASE ? p2 : p1).current?.focus();
      return null;
    }
    const secret = clear(p1);
    clear(p2);
    return secret;
  };
  return { p1, p2, pass, onPassphrase, error, take };
}
