import type { ReactNode } from "react";
import { WizardAside, type SummaryItem } from "../../components/flow/WizardAside";
import { baseName } from "../../lib/format";
import { KIND_INFO, type KnownKind } from "./fileKind";

const NEXT: Record<KnownKind | "any", ReactNode[]> = {
  any: [
    "copysse mira qué contiene el archivo.",
    "Te pide lo que falte: la frase de paso, la carpeta del proyecto o la cuenta.",
    "Antes de escribir nada, ves un resumen y lo confirmas.",
  ],
  account: [
    "Antes de instalar, ves un resumen y lo confirmas.",
    "La cuenta queda en este equipo, sin navegador ni iniciar sesión.",
    "Abre una terminal nueva y usa la herramienta como siempre.",
  ],
  extensions: [
    "Antes de instalar, ves qué trae y qué ejecuta código, y lo confirmas.",
    "Se instalan en la cuenta elegida; lo que ya hubiera no se toca salvo que lo digas.",
    "Abre una sesión nueva de la herramienta para usarlas.",
  ],
  conversations: [
    "Antes de traer nada, ves un resumen y lo confirmas.",
    "Las conversaciones se copian a este equipo; lo que ya hubiera se respalda.",
    <>Pulsa <strong>Copiar</strong> en la que quieras continuar y pégalo en una terminal.</>,
  ],
};

interface Props {
  path: string;
  kind?: KnownKind;
  /** Qué trae, en pocas palabras (si no, el tipo de archivo). */
  contents?: ReactNode;
  /** Lo demás elegido (p. ej., en qué cuenta se instala). */
  extra?: SummaryItem[];
}

/** Panel lateral de las pantallas de traer: el archivo, qué trae y lo que pasará al traerlo. */
export function ImportAside({ path, kind, contents, extra = [] }: Props) {
  return (
    <WizardAside next={NEXT[kind ?? "any"]} items={[
      { label: "Archivo", value: path ? <span className="break-all">{baseName(path)}</span> : null },
      { label: "Contiene", value: contents ?? (kind ? KIND_INFO[kind].badge : null) },
      ...extra,
    ]} />
  );
}
