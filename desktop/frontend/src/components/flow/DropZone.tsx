import { FileUp } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "../../lib/cn";
import { Button } from "../ui/button";
import type { FileDropping } from "./useFileDrop";

interface Props {
  drop: FileDropping;
  prompt: ReactNode;
  hint?: ReactNode;
  /** Extensión esperada (".copysse-auth"), como pista visible. */
  ext?: string;
  /** Zona grande (Inicio, primera vez en una pantalla de traer). */
  big?: boolean;
}

/** Aún no hay archivo: zona para soltarlo, con su botón «Elegir archivo…». */
export function DropZone({ drop, prompt, hint, ext, big = false }: Props) {
  return (
    <div {...drop.target}
      className={cn("flex items-center rounded-lg border-2 border-dashed transition-colors",
        big ? "flex-col justify-center gap-3 px-6 py-8 text-center" : "flex-wrap gap-x-4 gap-y-3 px-4 py-3.5",
        drop.over ? "border-primary bg-primary-soft/60" : "border-input bg-surface-muted/40 hover:border-muted-foreground/40")}>
      <span className={cn("flex shrink-0 items-center justify-center rounded-full bg-primary-soft text-primary-soft-foreground",
        big ? "size-12 [&_svg]:size-6" : "size-9 [&_svg]:size-4.5")}>
        <FileUp aria-hidden="true" />
      </span>
      <div className={cn("flex min-w-0 flex-1 flex-col gap-0.5", big ? "items-center" : "basis-52")}>
        <p className={cn("font-medium", big ? "text-[0.9375rem]" : "text-sm")}>{drop.over ? "Suéltalo aquí" : prompt}</p>
        {hint && <p className="text-[0.8125rem] text-muted-foreground">{hint}</p>}
        {ext && <p className="mt-1 font-mono text-xs text-muted-foreground">Archivo {ext}</p>}
      </div>
      <Button variant={big ? "primary" : "secondary"} size={big ? "md" : "sm"} onClick={drop.pick}>Elegir archivo…</Button>
    </div>
  );
}
