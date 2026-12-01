// Qué contiene un archivo (DetectFile) y cómo se dice. El backend mira el contenido, no la extensión.
import type { FileKind, FileKindId } from "../../bridge/types";
import type { FileStatus } from "../../components/FileDrop";
import type { Query } from "../../hooks/useQuery";

export type KnownKind = Exclude<FileKindId, "unknown">;

/** Cómo se dice cada tipo en una frase y cómo se llama en la tarjeta del archivo. */
export const KIND_INFO: Record<KnownKind, { contains: string; badge: string }> = {
  conversations: { contains: "conversaciones", badge: "Conversaciones" },
  extensions: { contains: "skills", badge: "Skills" },
  account: { contains: "una cuenta", badge: "Cuenta cifrada" },
};

export function isKnownKind(kind: FileKindId | undefined): kind is KnownKind {
  return kind !== undefined && kind !== "unknown";
}

export const UNKNOWN_TODO = "Elige el archivo que creaste con copysse en el otro equipo: un paquete de conversaciones o de skills, o un archivo de cuenta.";

/** Lo que dice la tarjeta del archivo: comprobándolo, de qué tipo es o que no es de copysse. */
export function fileStatus(kind: Query<FileKind>): FileStatus | undefined {
  if (kind.error) return { tone: "danger", label: "No se pudo leer" };
  if (!kind.data) return kind.loading ? { tone: "busy", label: "Comprobando…" } : undefined;
  return isKnownKind(kind.data.kind) ? { tone: "ok", label: KIND_INFO[kind.data.kind].badge } : { tone: "danger", label: "No es de copysse" };
}

/** Los apartados que vienen después de elegir el archivo (se enseñan en gris mientras no hay archivo). */
export const NEXT_SECTIONS: Record<KnownKind | "any", string[]> = {
  account: ["Ábrelo con su frase de paso", "En qué cuenta se instala"],
  conversations: ["Revisa el contenido", "Dónde está el proyecto en este equipo", "Qué más traer"],
  extensions: ["Revisa el contenido", "En qué cuenta se instalan", "Qué más"],
  any: ["Frase de paso, carpeta del proyecto o cuenta, según el archivo"],
};
