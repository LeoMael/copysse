import { useCallback, useState } from "react";

/**
 * Un hueco del DOM en el que otro componente pinta con createPortal (el pie de un diálogo, el panel lateral
 * de una pantalla). Se crea ya en el primer render: lo pintado está en el DOM desde el primer commit, sin
 * esperar a un segundo render (p. ej., para el foco inicial de un diálogo). `attach` va en el `ref` de un
 * elemento vacío que React no rellena (display: contents): ahí se cuelga el hueco.
 */
export function usePortalSlot(className: string, marker: string) {
  const [slot] = useState(() => {
    const el = document.createElement("div");
    el.className = className;
    el.setAttribute(marker, "");
    return el;
  });
  const attach = useCallback((host: HTMLElement | null) => {
    if (host && slot.parentNode !== host) host.appendChild(slot);
  }, [slot]);
  return { slot, attach };
}
