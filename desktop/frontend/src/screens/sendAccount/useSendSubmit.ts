import type { AuthExportMode } from "../../bridge/types";
import { usePassphrasePair, type PassphraseInput } from "../../components/flow/usePassphrasePair";
import type { Operation } from "../../hooks/useOperation";
import type { SendForm } from "./sendForm";

export interface SendSubmit extends Omit<PassphraseInput, "take"> {
  submit: (mode: AuthExportMode) => void;
}

/**
 * El envío: archivo cifrado o entrega por el servidor (la frase dos veces, larga y repetida igual: si no, se
 * dice junto a los campos y lo escrito se queda) o SSH. Al enviar, la frase sale de los campos una sola vez
 * y se borran. `server` es el servidor de la entrega ("" = el de por defecto).
 */
export function useSendSubmit(tool: string, account: string, form: SendForm, out: string, server: string, op: Operation): SendSubmit {
  const { take, ...phrase } = usePassphrasePair();
  const submit = (mode: AuthExportMode) => {
    if (form.via === "ssh") return void op.run((b) => b.StartAuthSend(tool, account, form.host.trim(), form.remote.trim(), mode));
    const secret = take(form.via === "server" ? "frase de entrega" : undefined);
    if (secret === null) return;
    if (form.via === "server") {
      return void op.run((b) => b.StartAccountPush({ server, tool, account, mode, ttlHours: form.ttl, keep: false }, secret));
    }
    void op.run((b) => b.StartAuthExport(tool, account, mode, out, secret));
  };
  return { ...phrase, submit };
}
