import { useEffect, useEffectEvent, useState, type CSSProperties, type DragEvent } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import { useToasts } from "../toasts/ToastProvider";

// Wails v2 (OnFileDrop con useDropTarget) solo acepta el drop sobre elementos con esta propiedad.
const WAILS_TARGET = { "--wails-drop-target": "drop" } as CSSProperties;

export interface FileDropTarget {
  style: CSSProperties;
  "data-testid": string;
  onDragOver: (e: DragEvent) => void;
  onDragLeave: () => void;
  onDrop: (e: DragEvent) => void;
}

export interface FileDropping {
  /** Se está arrastrando un archivo encima. */
  over: boolean;
  /** Abre el diálogo de elegir archivo. */
  pick: () => void;
  /** Props del elemento que recibe el archivo soltado. */
  target: FileDropTarget;
}

/**
 * Soltar o elegir un archivo: el archivo soltado llega por el puente (OnFileDrop de Wails) y el elegido
 * por PickFile (filtrado por la extensión, si la hay). Las dos vías acaban en `onPath`.
 */
export function useFileDrop(onPath: (path: string) => void, pickTitle: string, ext?: string): FileDropping {
  const bridge = useBridge();
  const toast = useToasts();
  const [over, setOver] = useState(false);
  const onDropped = useEffectEvent((paths: string[]) => {
    setOver(false);
    if (paths[0]) onPath(paths[0]);
  });
  useEffect(() => bridge.onFileDrop((paths) => onDropped(paths)), [bridge]);
  const pick = () => {
    bridge.PickFile(pickTitle, ext ? `*${ext}` : "").then((p) => p && onPath(p), (e: unknown) => toast("error", errorMessage(e)));
  };
  const target: FileDropTarget = {
    style: WAILS_TARGET,
    "data-testid": "dropzone",
    onDragOver: (e) => { e.preventDefault(); setOver(true); },
    onDragLeave: () => setOver(false),
    onDrop: (e) => e.preventDefault(),
  };
  return { over, pick, target };
}
