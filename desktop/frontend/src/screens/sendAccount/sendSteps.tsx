// Lo que hay que hacer en el otro equipo según cómo se lleve la cuenta. Lo usan el apartado «En el otro
// equipo», el panel «Resumen» y la pantalla de éxito: el mismo texto en los tres sitios.
import type { ReactNode } from "react";
import type { Destination } from "../../lib/destinations";
import type { Via } from "../types";
import type { Method } from "./sendForm";

const FILE_STEPS: ReactNode[] = [
  "Copia el archivo al otro equipo (USB, correo…).",
  <>Abre copysse → <strong>Traer</strong> → <strong>De un archivo</strong>.</>,
  "Elige el archivo y escribe la frase de paso (sin navegador ni iniciar sesión).",
  "Cuando termines, borra el archivo del USB o del correo.",
];

/** En qué «De dónde» está, si no es en un workspace cualquiera. */
function whereStep(place: Destination | undefined): ReactNode {
  if (!place) return null;
  return <> En «De dónde», <strong>{place.label}</strong>.</>;
}

const serverSteps = (phrase: boolean, place: Destination | undefined): ReactNode[] => [
  <>Abre copysse → <strong>Traer</strong> → <strong>De mi servidor</strong> → <strong>Cuenta</strong>.{whereStep(place)}</>,
  phrase ? "Elige la entrega y escribe la frase de entrega (sin navegador ni iniciar sesión)."
    : "Elige la entrega e instálala: no pide frase (ese equipo necesita copysse 0.4.0 o posterior).",
  "Hazlo antes de que caduque: en cuanto se instala, se borra del servidor.",
  <>Si ese equipo aún no tiene tu servidor: <strong>Servidor</strong> → <strong>Conectar un servidor</strong>.</>,
];

const sshSteps = (toolName: string): ReactNode[] => [
  `En el otro equipo abre ${toolName}: ya debería tener tu cuenta.`,
  <>Si no, abre copysse allí → <strong>Este equipo</strong>.</>,
];

const loginSteps = (toolName: string): ReactNode[] => [
  `Instala ${toolName} y copysse en el otro equipo.`,
  <>Abre copysse → <strong>Gestión</strong> → <strong>Cuentas</strong>.</>,
  <>Pulsa <strong>Iniciar sesión</strong> en la cuenta y aprueba en el navegador.</>,
];

/** Los pasos en el otro equipo: iniciar sesión allí, recibir por SSH, traer la entrega del servidor o el archivo. */
export function elsewhereSteps(method: Method, via: Via, toolName: string, phrase = true, place?: Destination): ReactNode[] {
  if (method === "login") return loginSteps(toolName);
  if (via === "server") return serverSteps(phrase, place);
  return via === "ssh" ? sshSteps(toolName) : FILE_STEPS;
}
