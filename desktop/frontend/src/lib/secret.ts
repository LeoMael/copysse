import type { RefObject } from "react";

/** Lee el secreto de un campo no controlado y lo borra en el acto. */
export function takeSecret(ref: RefObject<HTMLInputElement | null>): string {
  const el = ref.current;
  if (!el) return "";
  const value = el.value;
  el.value = "";
  return value;
}
