import { useState } from "react";

export interface Selection {
  ids: string[];
  has: (id: string) => boolean;
  toggle: (id: string) => void;
  set: (ids: string[]) => void;
}

/** Selección múltiple que se vacía sola cuando cambia `scope` (herramienta, cuenta, proyecto…). */
export function useSelection(scope: string): Selection {
  const [sel, setSel] = useState<{ scope: string; ids: string[] }>({ scope, ids: [] });
  const ids = sel.scope === scope ? sel.ids : [];
  return {
    ids,
    has: (id) => ids.includes(id),
    toggle: (id) => setSel({ scope, ids: ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id] }),
    set: (next) => setSel({ scope, ids: next }),
  };
}
