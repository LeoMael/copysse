import { useState } from "react";
import { useSelection, type Selection } from "../../hooks/useSelection";

/**
 * La selección de conversaciones, que empieza con las que ya venían marcadas (p. ej., «Enviar» en Gestión) mientras no
 * se toque ni se cambie de cuenta.
 */
export function usePreselected(scope: string, initial: string[] | undefined): Selection {
  const own = useSelection(scope);
  const [start] = useState(scope);
  const [touched, setTouched] = useState(!initial?.length);
  if (touched || scope !== start) return own;
  const ids = initial!;
  const set = (next: string[]) => { setTouched(true); own.set(next); };
  return { ids, set, has: (id) => ids.includes(id), toggle: (id) => set(ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]) };
}
