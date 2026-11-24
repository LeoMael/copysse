import { passphraseProblem, type PassphraseState } from "../../components/flow/passphrase";

interface HintInput {
  login: boolean;
  needsKey: boolean;
  ssh: boolean;
  host: string;
  pass: PassphraseState;
}

/** Qué falta o qué va a pasar al pulsar el botón principal, en una frase (para la barra de acciones). */
export function sendHint({ login, needsKey, ssh, host, pass }: HintInput): string {
  if (login) return "No hay nada que llevar: sigue los pasos en el otro equipo.";
  if (needsKey) return "Primero, crea la llave.";
  if (ssh) return host.trim() ? `Se envía a ${host.trim()}; antes lo confirmas.` : "Escribe el otro equipo (usuario@equipo).";
  const problem = passphraseProblem(pass);
  if (problem) return problem;
  return "Todo listo para crear el archivo cifrado.";
}
