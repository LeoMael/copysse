import { FileLock2, FolderOpen } from "lucide-react";
import { useId, type ReactNode } from "react";
import { errorMessage } from "../bridge/errors";
import { PathText } from "./flow/PathText";
import { useToasts } from "./toasts/ToastProvider";
import { Button } from "./ui/button";
import { Hint } from "./ui/input";
import { Skeleton } from "./ui/skeleton";

interface Props {
  label: string;
  value: string;
  onChange: (v: string) => void;
  /** Abre el diálogo nativo (PickFile/PickDir/SaveFile). "" = cancelado. */
  onPick: () => Promise<string>;
  pickLabel?: string;
  /** "file": un archivo (nombre destacado); "folder": una carpeta. */
  kind?: "file" | "folder";
  /** Texto sin ruta (p. ej., «La misma que en el otro equipo»). Sin él, se espera la ruta: esqueleto. */
  emptyText?: string;
  disabled?: boolean;
  hint?: ReactNode;
}

/**
 * Una ruta elegida con el diálogo del sistema: el nombre destacado, la carpeta debajo y «Cambiar…». No se
 * escribe a mano: nadie teclea rutas largas sin errores. La ruta entera está en el title.
 */
export function PathField({ label, value, onChange, onPick, pickLabel = "Cambiar…", kind = "file", emptyText, disabled, hint }: Props) {
  const id = useId();
  const toast = useToasts();
  const pick = () => onPick().then((p) => p && onChange(p), (e: unknown) => toast("error", errorMessage(e)));
  const Icon = kind === "folder" ? FolderOpen : FileLock2;
  return (
    <div className="flex flex-col gap-1.5">
      <span id={`${id}-l`} className="text-[0.8125rem] font-medium leading-5">{label}</span>
      <div role="group" aria-labelledby={`${id}-l`} aria-describedby={hint ? `${id}-h` : undefined}
        className="flex min-h-12 items-center gap-3 rounded-md border border-input bg-surface-muted/50 py-1.5 pl-3 pr-1.5">
        <Icon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        {value ? <PathText path={value} />
          : <div className="min-w-0 flex-1">{emptyText ? <span className="text-sm text-muted-foreground">{emptyText}</span>
            : <span role="status" aria-label="Calculando la ruta…"><Skeleton className="h-4 w-56" /></span>}</div>}
        <Button size="sm" onClick={pick} disabled={disabled} aria-label={`${pickLabel} (${label})`}>{pickLabel}</Button>
      </div>
      {hint && <Hint id={`${id}-h`}>{hint}</Hint>}
    </div>
  );
}
