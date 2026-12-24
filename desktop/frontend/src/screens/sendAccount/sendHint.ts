import { passphraseProblem, type PassphraseState } from "../../components/flow/passphrase";
import { destMissing, type Destination } from "../../lib/destinations";
import type { Via } from "../types";

interface HintInput {
  login: boolean;
  needsKey: boolean;
  via: Via;
  host: string;
  /** Este destino pide una frase. */
  asks: boolean;
  pass: PassphraseState;
  /** Dónde va dentro del servidor. */
  place?: Destination;
}

/** Qué falta para poder llevarla, en una frase ("" = nada). */
export function sendMissing({ login, needsKey, via, host, asks, pass, place }: HintInput): string {
  if (login) return "No hay nada que llevar: desmárcala o elige otra forma de llevarla.";
  if (needsKey) return "Primero, crea la llave.";
  if (via === "ssh") return host.trim() ? "" : "Escribe el otro equipo (usuario@equipo).";
  if (via === "server" && destMissing(place)) return destMissing(place);
  return asks ? passphraseProblem(pass, via === "server" ? "frase de entrega" : undefined) : "";
}

/** Qué falta o qué va a pasar al pulsar el botón principal, en una frase (para la barra de acciones). */
export function sendHint(input: HintInput): string {
  const { login, via, host, asks } = input;
  if (login) return "No hay nada que llevar: sigue los pasos en el otro equipo.";
  const missing = sendMissing(input);
  if (missing) return missing;
  if (via === "ssh") return `Se envía a ${host.trim()}; antes lo confirmas.`;
  if (via === "server" && !asks) return "Sin frase: antes de subirla verás lo que se pierde y lo confirmarás.";
  return via === "server" ? "Antes de subirla verás los riesgos y los confirmarás." : "Todo listo para crear el archivo cifrado.";
}
