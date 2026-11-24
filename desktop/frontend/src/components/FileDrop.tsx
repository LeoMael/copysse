import type { ReactNode } from "react";
import { DropZone } from "./flow/DropZone";
import { FileCard, type FileStatus } from "./flow/FileCard";
import { useFileDrop } from "./flow/useFileDrop";

export type { FileStatus } from "./flow/FileCard";

interface Props {
  path: string;
  onPath: (path: string) => void;
  /** Extensión esperada, p. ej. ".copysse-auth" (filtra el diálogo de elegir). Sin ella, cualquier archivo. */
  ext?: string;
  /** Título del diálogo de elegir archivo. */
  pickTitle: string;
  /** Texto cuando aún no hay archivo. */
  prompt?: ReactNode;
  hint?: ReactNode;
  /** Zona grande (Inicio, Importar). */
  big?: boolean;
  /** Qué se sabe del archivo elegido (comprobándolo, reconocido, no válido). */
  status?: FileStatus;
}

/** Soltar o elegir un archivo: sin archivo, la zona para soltarlo; con él, su tarjeta (que acepta otro). */
export function FileDrop({ path, onPath, ext, pickTitle, prompt, hint, big = false, status }: Props) {
  const drop = useFileDrop(onPath, pickTitle, ext);
  if (path) return <FileCard path={path} drop={drop} status={status} />;
  return <DropZone drop={drop} prompt={prompt ?? <>Suelta aquí el archivo {ext}</>} hint={hint} ext={ext} big={big} />;
}
