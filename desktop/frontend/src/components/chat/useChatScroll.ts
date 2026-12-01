import { useCallback, useLayoutEffect, useRef, type RefObject } from "react";

export interface ChatScroll {
  /** Antes de añadir mensajes por arriba: lo que se ve se queda en su sitio. */
  hold: () => void;
  /** Cambió el alto de lo añadido; con `loaded`, ya no cambia más. */
  grown: (loaded: boolean) => void;
  onScroll: () => void;
}

/** El desplazamiento de un chat (`ref`, su zona de mensajes): empieza por el final y, al añadir mensajes anteriores, no salta. */
export function useChatScroll(ref: RefObject<HTMLDivElement | null>, ready: boolean): ChatScroll {
  /** Lo que hay desde lo alto de la vista hasta el final, mientras se cargan anteriores (null: no se cargan). */
  const held = useRef<number | null>(null);
  useLayoutEffect(() => {
    if (ready && ref.current) ref.current.scrollTop = ref.current.scrollHeight;
  }, [ref, ready]);
  const measure = useCallback(() => { if (ref.current) held.current = ref.current.scrollHeight - ref.current.scrollTop; }, [ref]);
  const grown = useCallback((loaded: boolean) => {
    const el = ref.current;
    if (!el || held.current === null) return;
    el.scrollTop = el.scrollHeight - held.current;
    if (loaded) held.current = null;
  }, [ref]);
  const onScroll = useCallback(() => { if (held.current !== null) measure(); }, [measure]);
  return { hold: measure, grown, onScroll };
}
