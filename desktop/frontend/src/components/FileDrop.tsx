import { FileUp } from "lucide-react";
import { useEffect, useEffectEvent, useState, type CSSProperties, type DragEvent, type ReactNode } from "react";
import { useBridge } from "../bridge/context";
import { errorMessage } from "../bridge/errors";
import { useToasts } from "./toasts/ToastProvider";
import { baseName } from "../lib/format";

interface Props {
  path: string;
  onPath: (path: string) => void;
  /** Extensión esperada, p. ej. ".copysse" o ".copysse-auth". Sin ella, cualquier archivo. */
  ext?: string;
  /** Título del diálogo de elegir archivo. */
  pickTitle: string;
  /** Texto cuando aún no hay archivo (por defecto, "Suelta aquí el archivo <ext> o elígelo"). */
  prompt?: ReactNode;
  /** Zona grande (Inicio). */
  big?: boolean;
}

// Wails v2 (OnFileDrop con useDropTarget) solo acepta el drop sobre elementos con esta propiedad.
const WAILS_TARGET = { "--wails-drop-target": "drop" } as CSSProperties;

export function FileDrop({ path, onPath, ext, pickTitle, prompt, big = false }: Props) {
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

  return (
    <div className={`dropzone${big ? " dropzone-big" : ""}${over ? " dropzone-over" : ""}`} style={WAILS_TARGET} data-testid="dropzone"
      onDragOver={(e) => { prevent(e); setOver(true); }} onDragLeave={() => setOver(false)} onDrop={prevent}>
      <FileUp size={big ? 44 : 32} aria-hidden="true" />
      {path ? (
        <p>Archivo elegido: <strong>{baseName(path)}</strong> <span className="hint mono">{path}</span></p>
      ) : (
        <p>{prompt ?? <>Suelta aquí el archivo <strong>{ext}</strong> o elígelo</>}</p>
      )}
      <button type="button" className="btn" onClick={pick}>
        {path ? "Elegir otro…" : "Elegir archivo…"}
      </button>
    </div>
  );
}
