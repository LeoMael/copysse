import { useState } from "react";

/** Navegación por id de paso (la lista puede cambiar sin perder dónde estás). */
export function useSteps<T extends string>(ids: readonly T[], first: T) {
  const [id, setId] = useState<T>(first);
  const index = Math.max(0, ids.indexOf(id));
  return {
    id: ids[index] ?? first,
    index,
    go: setId,
    next: () => setId(ids[Math.min(index + 1, ids.length - 1)] ?? id),
    back: () => setId(ids[Math.max(index - 1, 0)] ?? id),
  };
}
