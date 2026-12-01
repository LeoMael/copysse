// Lo que hay que hacer en el otro equipo tras llevar varias cosas (panel «Resumen» y resultado).
import type { ReactNode } from "react";
import type { Via, What } from "../types";

const SERVER: ReactNode = <>Abre copysse → <strong>Traer</strong> → <strong>De mi servidor</strong> y elige qué traer, una cosa cada vez.</>;
const SERVER_ACCOUNT: ReactNode = "La cuenta pide su frase de entrega (si la lleva), sirve una sola vez y caduca: tráela a tiempo.";
const FILE: ReactNode[] = [
  "Copia los archivos al otro equipo (USB, correo…).",
  <>Abre copysse → <strong>Traer</strong> → <strong>De un archivo</strong> y suéltalos, uno cada vez.</>,
];
const FILE_ACCOUNT: ReactNode = "La cuenta pide su frase de paso. Cuando termines, borra los archivos del USB o del correo.";

export function groupSteps(whats: What[], via: Via): ReactNode[] {
  if (whats.length === 0) return [];
  const account = whats.includes("account");
  if (via === "server") return account ? [SERVER, SERVER_ACCOUNT] : [SERVER];
  return account ? [...FILE, FILE_ACCOUNT] : FILE;
}
