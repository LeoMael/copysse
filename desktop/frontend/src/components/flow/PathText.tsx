import { cn } from "../../lib/cn";
import { splitPath } from "./filePath";

/**
 * Una ruta para leer: el nombre destacado y, debajo, «en <carpeta>». La ruta entera va en el title. Con
 * `wrap`, se parte en varias líneas en lugar de recortarse (p. ej., el archivo ya creado).
 */
export function PathText({ path, wrap = false }: { path: string; wrap?: boolean }) {
  const { name, dir } = splitPath(path);
  const fit = wrap ? "break-all" : "truncate";
  return (
    <div className="flex min-w-0 flex-1 flex-col leading-5">
      <span className={cn("text-sm font-medium", fit)} title={path}>{name}</span>
      {dir && <span className={cn("text-xs text-muted-foreground", fit)} title={path}>en {dir}</span>}
    </div>
  );
}
