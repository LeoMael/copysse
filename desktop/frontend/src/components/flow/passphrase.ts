// Lo único que se sabe de una frase de paso fuera del DOM: su longitud y si las dos coinciden.

export const MIN_PASSPHRASE = 12;

export interface PassphraseState {
  length: number;
  /** Se escribió algo en «Repite la frase de paso». */
  repeated: boolean;
  match: boolean;
}

export const EMPTY_PASSPHRASE: PassphraseState = { length: 0, repeated: false, match: false };

/** La frase sirve: larga de sobra y repetida igual. */
export function passphraseOk(s: PassphraseState): boolean {
  return s.length >= MIN_PASSPHRASE && s.match;
}

/** Qué le falta a la frase, en una frase ("" si nada). `what`: cómo se llama («frase de entrega»). */
export function passphraseProblem(s: PassphraseState, what = "frase de paso"): string {
  if (s.length === 0) return `Falta la ${what}.`;
  if (s.length < MIN_PASSPHRASE) return `La ${what} necesita ${MIN_PASSPHRASE} caracteres como mínimo.`;
  if (!s.match) return `Las dos ${what.replace(/^frase/, "frases")} no coinciden.`;
  return "";
}

/** Compara los dos campos al vuelo sin sacar el texto de ellos. */
export function readPassphrase(first: HTMLInputElement | null, second: HTMLInputElement | null): PassphraseState {
  const a = first?.value ?? "";
  const b = second?.value ?? "";
  return { length: a.length, repeated: b.length > 0, match: a.length > 0 && a === b };
}
