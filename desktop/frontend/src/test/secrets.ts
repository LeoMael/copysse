import { expect } from "vitest";

function storageText(): string {
  const dump = (s: Storage) => Array.from({ length: s.length }, (_, i) => `${s.key(i)}=${s.getItem(s.key(i)!)}`).join(";");
  return dump(localStorage) + dump(sessionStorage);
}

/** El secreto no está en el almacenamiento del navegador, ni en el DOM, ni en ningún campo. */
export function expectNowhere(secret: string) {
  expect(storageText()).not.toContain(secret);
  expect(document.body.innerHTML).not.toContain(secret);
  document.querySelectorAll("input").forEach((el) => expect(el.value).not.toContain(secret));
}
