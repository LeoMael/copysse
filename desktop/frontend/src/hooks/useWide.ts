import { useCallback, useState } from "react";

/** Los px de un rem ahora mismo (crece con la ventana y con el zoom del usuario). jsdom no lo sabe: 16. */
export function rootFontSize(): number {
  return parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
}

/**
 * Si un elemento mide al menos `rem` de ancho: se recalcula al redimensionar y deja de mirarse al desmontar. Para lo que
 * el CSS no puede decidir (un diálogo o un panel); lo demás, con container queries. `attach` va en el `ref` del elemento.
 */
export function useWide(rem: number) {
  const [wide, setWide] = useState(false);
  const attach = useCallback((el: HTMLElement | null) => {
    if (!el) return;
    const observer = new ResizeObserver(() => setWide(el.clientWidth >= rem * rootFontSize()));
    observer.observe(el);
    return () => observer.disconnect();
  }, [rem]);
  return { attach, wide };
}
