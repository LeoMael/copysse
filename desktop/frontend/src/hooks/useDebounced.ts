import { useEffect, useState } from "react";

/** El valor, pero solo cuando lleva `ms` sin cambiar (para filtros mientras se escribe). */
export function useDebounced<T>(value: T, ms = 150): T {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setSettled(value), ms);
    return () => clearTimeout(t);
  }, [value, ms]);
  return settled;
}
