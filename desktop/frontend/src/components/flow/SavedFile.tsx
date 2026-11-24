import { FileArchive, FileLock2 } from "lucide-react";
import { CopyButton } from "../CopyButton";
import { PathText } from "./PathText";

/** Dónde quedó el archivo creado: nombre, carpeta y «Copiar ruta» (para buscarlo o adjuntarlo). */
export function SavedFile({ path, locked = false }: { path: string; locked?: boolean }) {
  const Icon = locked ? FileLock2 : FileArchive;
  return (
    <div role="group" aria-label="Archivo creado" className="flex items-center gap-3 rounded-lg border border-border bg-surface-muted/50 px-3.5 py-3">
      <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-soft-foreground">
        <Icon className="size-4.5" aria-hidden="true" />
      </span>
      <PathText path={path} wrap />
      <CopyButton text={path} label="Copiar ruta" />
    </div>
  );
}
