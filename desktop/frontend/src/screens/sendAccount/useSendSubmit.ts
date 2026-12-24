import type { AuthExportMode } from "../../bridge/types";
import { passphraseOk } from "../../components/flow/passphrase";
import { usePassphrasePair, type PassphraseInput } from "../../components/flow/usePassphrasePair";
import type { Operation } from "../../hooks/useOperation";
import type { Destination } from "../../lib/destinations";
import { takeSecret } from "../../lib/secret";
import type { StartOp } from "../send/sendPart";
import { LOOSE_REQ } from "../send/useLoose";
import type { Via } from "../types";
import type { SendForm } from "./sendForm";

export interface SendSubmit extends Omit<PassphraseInput, "take"> {
  /** Este destino pide una frase. */
  asks: boolean;
  /** La frase está bien escrita o no hace falta. */
  phraseOk: boolean;
  /** La operación, con la frase ya sacada de sus campos; null si la frase no vale (se dice junto a ellos). */
  take: (mode: AuthExportMode) => StartOp | null;
  submit: (mode: AuthExportMode) => void;
  /** La frase deja de pedirse (o vuelve): sus campos se vacían. */
  forget: () => void;
}

/** Donde el servidor podría leerla (un workspace sin cifrar) o la baja cualquiera (suelta), la frase no se puede apagar. */
export const phraseForced = (place: Destination | undefined): boolean => place !== undefined && (place.plain || place.kind === "loose");

/** Se pide frase: siempre en un archivo, nunca por SSH y, por el servidor, salvo que se apague donde se puede. */
export function asksPhrase(via: Via, form: SendForm, place: Destination | undefined): boolean {
  return via === "file" || (via === "server" && (form.phrase || phraseForced(place)));
}

/**
 * El envío: archivo cifrado o entrega por el servidor (la frase dos veces, larga y repetida igual: si no, se
 * dice junto a los campos y lo escrito se queda) o SSH. Al enviar, la frase sale de los campos una sola vez
 * y se borran. Por el servidor la frase se puede apagar (noPassphrase): entonces va vacía y el backend lo confirma
 * como peligro. `place` es dónde va dentro del servidor: un workspace o suelta.
 */
export function useSendSubmit(tool: string, account: string, form: SendForm, via: Via, out: string, place: Destination | undefined, op: Operation): SendSubmit {
  const { take: takePhrase, ...phrase } = usePassphrasePair();
  const asks = asksPhrase(via, form, place);
  const take = (mode: AuthExportMode): StartOp | null => {
    if (via === "ssh") return (b) => b.StartAuthSend(tool, account, form.host.trim(), form.remote.trim(), mode);
    const secret = asks ? takePhrase(via === "server" ? "frase de entrega" : undefined) : "";
    if (secret === null) return null;
    if (via === "file") return (b) => b.StartAuthExport(tool, account, mode, out, secret);
    if (!place) return null;
    const { server, space } = place;
    if (place.kind === "loose") {
      return (b) => b.StartLoosePush({ ...LOOSE_REQ, server, kind: "account", tool, account, mode, ttlHours: form.ttl, label: form.label.trim() }, secret);
    }
    return (b) => b.StartAccountPush({ server, space, tool, account, mode, ttlHours: form.ttl, keep: false, noPassphrase: !asks }, secret);
  };
  const submit = (mode: AuthExportMode) => {
    const start = take(mode);
    if (start) void op.run(start);
  };
  const forget = () => {
    for (const field of [phrase.p1, phrase.p2]) {
      takeSecret(field);
      field.current?.dispatchEvent(new Event("input", { bubbles: true }));
    }
  };
  return { ...phrase, asks, phraseOk: !asks || passphraseOk(phrase.pass), take, submit, forget };
}
