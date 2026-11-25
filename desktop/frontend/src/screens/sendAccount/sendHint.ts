import { passphraseProblem, type PassphraseState } from "../../components/flow/passphrase";
import type { Via } from "./sendForm";

interface HintInput {
  login: boolean;
  needsKey: boolean;
  via: Via;
  host: string;
  pass: PassphraseState;
}

/** Qué falta o qué va a pasar al pulsar el botón principal, en una frase (para la barra de acciones). */
export function sendHint({ login, needsKey, via, host, pass }: HintInput): string {
  if (login) return "No hay nada que llevar: sigue los pasos en el otro equipo.";
  if (needsKey) return "Primero, crea la llave.";
  if (via === "ssh") return host.trim() ? `Se envía a ${host.trim()}; antes lo confirmas.` : "Escribe el otro equipo (usuario@equipo).";
  const problem = passphraseProblem(pass, via === "server" ? "frase de entrega" : undefined);
  if (problem) return problem;
  return via === "server" ? "Antes de subirla verás los riesgos y los confirmarás." : "Todo listo para crear el archivo cifrado.";
}
