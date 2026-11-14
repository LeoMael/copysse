// Qué contiene un archivo (DetectFile) y cómo se dice. El backend mira el contenido, no la extensión.
import { LoaderCircle } from "lucide-react";
import type { FileKindId, Line } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { LineList } from "../../components/LineList";
import type { ScreenId } from "../types";

export type KnownKind = Exclude<FileKindId, "unknown">;

/** La pantalla de cada tipo y cómo se dice en una frase. */
export const KIND_INFO: Record<KnownKind, { screen: ScreenId; contains: string; title: string }> = {
  conversations: { screen: "receiveChats", contains: "conversaciones", title: "Traer conversaciones" },
  account: { screen: "receiveAccount", contains: "una cuenta", title: "Traer mi cuenta" },
};

export function isKnownKind(kind: FileKindId | undefined): kind is KnownKind {
  return kind === "conversations" || kind === "account";
}

export const UNKNOWN_TODO = "Elige el archivo que creaste con copysse en el otro equipo: un paquete de conversaciones o un archivo de cuenta.";

/** El archivo no es de copysse: se dice en lenguaje llano, con el detalle del backend. */
export function UnknownFileNote({ detail, error }: { detail: Line[]; error?: string }) {
  return (
    <Callout tone="danger" role="alert" title={error ?? "Este archivo no es de copysse: no contiene conversaciones ni una cuenta."}>
      {!error && <LineList lines={detail} />}
      <p className="text-muted-foreground"><strong className="font-medium text-foreground">Qué hacer:</strong> {UNKNOWN_TODO}</p>
    </Callout>
  );
}

export function CheckingFile() {
  return (
    <p className="flex items-center gap-2 text-[13px] text-muted-foreground" role="status">
      <LoaderCircle className="size-4 animate-spin" aria-hidden="true" /> Comprobando qué contiene el archivo…
    </p>
  );
}

/** El archivo es del otro tipo: se trae igual, aquí mismo, y se dice. */
export function OtherKindNote({ expected, got }: { expected: KnownKind; got: KnownKind }) {
  return (
    <Callout tone="info" role="status" aria-label="Otro tipo de archivo"
      title={`Este archivo contiene ${KIND_INFO[got].contains}, no ${KIND_INFO[expected].contains}.`}>
      <p className="text-muted-foreground">No pasa nada: te lo traemos igual desde aquí.</p>
    </Callout>
  );
}
