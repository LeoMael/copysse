// Lo que hay que hacer en el otro equipo con las conversaciones (panel «Resumen» y éxito).
import type { ReactNode } from "react";

export const CHATS_NEXT: ReactNode[] = [
  "Copia el archivo al otro equipo (USB, correo…).",
  <>Abre copysse → <strong>Traer</strong> → <strong>De un archivo</strong>.</>,
  <>Suelta el archivo y pulsa <strong>Traer</strong>. Allí te dirá cómo continuar cada chat.</>,
];

export const CHATS_LOOSE_NEXT: ReactNode[] = [
  <>En el otro equipo abre copysse → <strong>Traer</strong> → <strong>De mi servidor</strong>.</>,
  <>En <strong>Suelto</strong>, pulsa <strong>Bajar</strong> y escribe su frase, si la lleva.</>,
];

export const CHATS_SERVER_NEXT: ReactNode[] = [
  <>En el otro equipo abre copysse → <strong>Traer</strong> → <strong>De mi servidor</strong>.</>,
  <>Pulsa <strong>Traer</strong> en la que quieras: te dirá cómo continuarla.</>,
];
