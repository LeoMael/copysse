import { useCallback, useState, type UIEvent } from "react";
import { rowWindow, type RowWindow } from "../lib/windowing";
import { rootFontSize } from "./useWide";

interface View { top: number; height: number; rem: number }

export interface Rows extends RowWindow {
  /** Alto de cada fila, en px. */
  rowHeight: number;
  onScroll: (e: UIEvent<HTMLElement>) => void;
  /** En el elemento que se desplaza: mide lo que se ve al montarse y cada vez que cambia de tamaño. */
  attach: (el: HTMLElement | null) => (() => void) | undefined;
}

const measure = (el: HTMLElement): View => ({ top: el.scrollTop, height: el.clientHeight, rem: rootFontSize() });

/**
 * Virtualiza una lista dentro de un contenedor con scroll, con filas de `rowRem` rem. La altura visible se mide; mientras
 * no se conoce (o en jsdom, que no mide) se usa `fallbackViewport`.
 */
export function useRowWindow(count: number, rowRem: number, fallbackViewport = 480): Rows {
  const [view, setView] = useState<View>({ top: 0, height: 0, rem: 16 });
  const onScroll = useCallback((e: UIEvent<HTMLElement>) => setView(measure(e.currentTarget)), []);
  const attach = useCallback((el: HTMLElement | null) => {
    if (!el) return;
    const observer = new ResizeObserver(() => setView(measure(el)));
    observer.observe(el);
    return () => observer.disconnect();
  }, []);
  const rowHeight = Math.round(rowRem * view.rem);
  return { ...rowWindow(count, rowHeight, view.top, view.height || fallbackViewport), rowHeight, onScroll, attach };
}
