// Lo que hay que hacer en el otro equipo según cómo se lleve la cuenta. Lo usan el apartado «En el otro
// equipo», el panel «Resumen» y la pantalla de éxito: el mismo texto en los tres sitios.
import type { ReactNode } from "react";
import type { Method, SendForm } from "./sendForm";

const FILE_STEPS: ReactNode[] = [
  "Copia el archivo al otro equipo (USB, correo…).",
  <>Abre copysse → <strong>Traer mi cuenta</strong>.</>,
  "Elige el archivo y escribe la frase de paso (sin navegador ni iniciar sesión).",
  "Cuando termines, borra el archivo del USB o del correo.",
];

const sshSteps = (toolName: string): ReactNode[] => [
  `En el otro equipo abre ${toolName}: ya debería tener tu cuenta.`,
  <>Si no, abre copysse allí → <strong>Diagnóstico</strong>.</>,
];

const loginSteps = (toolName: string): ReactNode[] => [
  `Instala ${toolName} y copysse en el otro equipo.`,
  <>Abre copysse → <strong>Mis cuentas</strong>.</>,
  <>Pulsa <strong>Iniciar sesión</strong> en la cuenta y aprueba en el navegador.</>,
];

/** Los pasos en el otro equipo: iniciar sesión allí, recibir por SSH o traer el archivo. */
export function elsewhereSteps(method: Method, via: SendForm["via"], toolName: string): ReactNode[] {
  if (method === "login") return loginSteps(toolName);
  return via === "ssh" ? sshSteps(toolName) : FILE_STEPS;
}
