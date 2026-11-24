import "@testing-library/jest-dom/vitest";
import { configure } from "@testing-library/react";

// jsdom no trae lo que usan las primitivas de Radix (Select, DropdownMenu, ScrollArea, Tooltip).
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
globalThis.ResizeObserver ??= ResizeObserverStub as unknown as typeof ResizeObserver;

const proto = Element.prototype as unknown as Record<string, unknown>;
proto.hasPointerCapture ??= () => false;
proto.setPointerCapture ??= () => {};
proto.releasePointerCapture ??= () => {};
proto.scrollIntoView ??= () => {};

// jsdom no aplica CSS: el panel lateral de las pantallas (PageAside) estaría siempre «visible» y repetiría
// lo que ya dice el formulario. Las búsquedas por texto lo ignoran, como una ventana estrecha; los tests
// del panel lo buscan por su rol (complementary, «Resumen»).
configure({ defaultIgnore: "script, style, [data-page-aside], [data-page-aside] *" });

// Las preferencias recordadas (localStorage) no pasan de un test a otro.
afterEach(() => localStorage.clear());
