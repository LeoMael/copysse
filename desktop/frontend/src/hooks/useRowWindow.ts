import { useCallback, useState, type UIEvent } from "react";
import { rowWindow, type RowWindow } from "../lib/windowing";

/**
 * Virtualiza una lista dentro de un contenedor con scroll. `viewport` es la altura visible: se mide al
 * desplazar y, mientras no se conoce (o en jsdom, que no mide), se usa `fallbackViewport`.
 */
export function useRowWindow(count: number, rowHeight: number, fallbackViewport = 480): RowWindow & { onScroll: (e: UIEvent<HTMLElement>) => void } {
  const [view, setView] = useState({ top: 0, height: 0 });
  const onScroll = useCallback((e: UIEvent<HTMLElement>) => {
    const el = e.currentTarget;
    setView({ top: el.scrollTop, height: el.clientHeight });
  }, []);
  return { ...rowWindow(count, rowHeight, view.top, view.height || fallbackViewport), onScroll };
}
