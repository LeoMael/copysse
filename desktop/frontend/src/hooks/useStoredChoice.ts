import { useState } from "react";

/** Lo guardado con `key` si es uno de `allowed`; si no (o sin almacenamiento), `fallback`. */
export function readChoice<T extends string>(key: string, allowed: readonly T[], fallback: T): T {
  try {
    const v = localStorage.getItem(key);
    return allowed.find((a) => a === v) ?? fallback;
  } catch {
    return fallback; // sin almacenamiento (privado, bloqueado…): lo de siempre
  }
}

/**
 * Una preferencia de la interfaz que se recuerda en este equipo (p. ej., la vista de Gestión → Cuentas). Si el
 * almacenamiento no está disponible o guarda algo que ya no vale, se usa `fallback`; nunca falla.
 */
export function useStoredChoice<T extends string>(key: string, allowed: readonly T[], fallback: T): [T, (v: T) => void] {
  const [value, setValue] = useState(() => readChoice(key, allowed, fallback));
  const set = (v: T) => {
    setValue(v);
    try {
      localStorage.setItem(key, v);
    } catch {
      // Sin almacenamiento: vale para esta sesión.
    }
  };
  return [value, set];
}
