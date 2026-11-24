import { useRef, useState, type RefObject } from "react";
import type { AuthExportMode } from "../../bridge/types";
import { EMPTY_PASSPHRASE, MIN_PASSPHRASE, passphraseProblem, type PassphraseState } from "../../components/flow/passphrase";
import type { Operation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";
import type { SendForm } from "./sendForm";

export interface SendSubmit {
  p1: RefObject<HTMLInputElement | null>;
  p2: RefObject<HTMLInputElement | null>;
  /** Longitud y coincidencia de la frase (nunca el texto). */
  pass: PassphraseState;
  onPassphrase: (s: PassphraseState) => void;
  /** Por qué no se envió (frase corta o distinta); "" si nada. */
  error: string;
  submit: (mode: AuthExportMode) => void;
}

/** Lee el secreto, vacía el campo y avisa al medidor (que vuelve a cero). */
function take(ref: RefObject<HTMLInputElement | null>): string {
  const value = takeSecret(ref);
  ref.current?.dispatchEvent(new Event("input", { bubbles: true }));
  return value;
}

/**
 * El envío: archivo cifrado (la frase dos veces, larga y repetida igual: si no, se dice junto a los campos
 * y lo escrito se queda) o SSH. Al enviar, la frase sale de los campos una sola vez y se borran.
 */
export function useSendSubmit(tool: string, account: string, form: SendForm, out: string, op: Operation): SendSubmit {
  const p1 = useRef<HTMLInputElement>(null);
  const p2 = useRef<HTMLInputElement>(null);
  const [pass, setPass] = useState<PassphraseState>(EMPTY_PASSPHRASE);
  const [error, setError] = useState("");
  const onPassphrase = (s: PassphraseState) => {
    setPass(s);
    if (error && !passphraseProblem(s)) setError("");
  };
  const submit = (mode: AuthExportMode) => {
    if (form.via === "ssh") return void op.run((b) => b.StartAuthSend(tool, account, form.host.trim(), form.remote.trim(), mode));
    const problem = passphraseProblem(pass);
    setError(problem);
    if (problem) return (pass.length >= MIN_PASSPHRASE ? p2 : p1).current?.focus();
    const secret = take(p1);
    take(p2);
    void op.run((b) => b.StartAuthExport(tool, account, mode, out, secret));
  };
  return { p1, p2, pass, onPassphrase, error, submit };
}
