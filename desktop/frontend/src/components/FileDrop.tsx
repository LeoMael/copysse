import { FileCheck2, FileUp } from "lucide-react";
import { useEffect, useEffectEvent, useState, type CSSProperties, type DragEvent, type ReactNode } from "react";
import { useBridge } from "../bridge/context";
import { errorMessage } from "../bridge/errors";
import { cn } from "../lib/cn";
import { baseName } from "../lib/format";
import { useToasts } from "./toasts/ToastProvider";
import { Button } from "./ui/button";

interface Props {
  path: string;
  onPath: (path: string) => void;
  /** Extensión esperada, p. ej. ".copysse-auth" (solo filtra el diálogo de elegir). Sin ella, cualquier archivo. */
  ext?: string;
  /** Título del diálogo de elegir archivo. */
  pickTitle: string;
  /** Texto cuando aún no hay archivo. */
  prompt?: ReactNode;
  hint?: ReactNode;
  /** Zona grande (Inicio, Importar). */
  big?: boolean;
}

// Wails v2 (OnFileDrop con useDropTarget) solo acepta el drop sobre elementos con esta propiedad.
const WAILS_TARGET = { "--wails-drop-target": "drop" } as CSSProperties;

export function FileDrop({ path, onPath, ext, pickTitle, prompt, hint, big = false }: Props) {
  const bridge = useBridge();
  const toast = useToasts();
  const [over, setOver] = useState(false);
  const onDropped = useEffectEvent((paths: string[]) => {
    setOver(false);
    if (paths[0]) onPath(paths[0]);
  });
  useEffect(() => bridge.onFileDrop((paths) => onDropped(paths)), [bridge]);
  const prevent = (e: DragEvent) => e.preventDefault();
  const pick = () =>
    bridge.PickFile(pickTitle, ext ? `*${ext}` : "").then((p) => p && onPath(p), (e: unknown) => toast("error", errorMessage(e)));
  const Icon = path ? FileCheck2 : FileUp;

  return (
    <div style={WAILS_TARGET} data-testid="dropzone"
      onDragOver={(e) => { prevent(e); setOver(true); }} onDragLeave={() => setOver(false)} onDrop={prevent}
      className={cn(
        "flex items-center gap-4 rounded-lg border border-dashed bg-surface transition-colors",
        big ? "flex-col justify-center gap-3 px-6 py-8 text-center" : "px-4 py-3.5",
        over ? "border-primary bg-primary-soft/50" : "border-input hover:border-muted-foreground/50",
      )}>
      <span className={cn("flex shrink-0 items-center justify-center rounded-full",
        big ? "size-12 bg-primary-soft text-primary [&_svg]:size-6" : "size-9 bg-surface-muted text-muted-foreground [&_svg]:size-4.5",
        path && "bg-success-soft text-success")}>
        <Icon aria-hidden="true" />
      </span>
      <div className={cn("flex min-w-0 flex-1 flex-col", big && "items-center")}>
        {path ? (
          <>
            <p className="truncate text-sm font-medium" title={path}>{baseName(path)}</p>
            <p className="truncate font-mono text-xs text-muted-foreground" title={path}>{path}</p>
          </>
        ) : (
          <>
            <p className={cn("font-medium", big ? "text-[15px]" : "text-sm")}>{prompt ?? <>Suelta aquí el archivo {ext}</>}</p>
            {hint && <p className="text-[13px] text-muted-foreground">{hint}</p>}
          </>
        )}
      </div>
      <Button variant={path || !big ? "secondary" : "primary"} size={big ? "md" : "sm"} onClick={pick}>
        {path ? "Elegir otro…" : "Elegir archivo…"}
      </Button>
    </div>
  );
}
