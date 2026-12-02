import html from "../../index.html?raw";
import { readChoice } from "../hooks/useStoredChoice";
import {
  APPEARANCE_DEFAULTS, APPEARANCE_KEYS, DENSITIES, TEXT_SIZES, applyDensity, applyTextSize, applyTheme, resolveTheme, storedTheme,
  watchSystemTheme,
} from "./appearance";

const root = document.documentElement;
const BOOT = /<script>([\s\S]*?)<\/script>/.exec(html)?.[1] ?? "";

/** Un matchMedia de mentira: el sistema en oscuro o en claro, y quién escucha sus cambios. */
function fakeSystem(dark: boolean) {
  const listeners = new Set<() => void>();
  const query = {
    get matches() { return state.dark; },
    addEventListener: (_: string, cb: () => void) => listeners.add(cb),
    removeEventListener: (_: string, cb: () => void) => listeners.delete(cb),
  };
  const state = { dark, listeners, flip(to: boolean) { state.dark = to; listeners.forEach((cb) => cb()); } };
  vi.stubGlobal("matchMedia", vi.fn(() => query));
  return state;
}

function clearRoot() {
  delete root.dataset.theme;
  delete root.dataset.text;
  delete root.dataset.density;
}

afterEach(() => {
  vi.unstubAllGlobals();
  clearRoot();
});

describe("Ajustes: tema, tamaño del texto y densidad en <html>", () => {
  it("«Sistema» sigue al equipo; Claro y Oscuro, siempre lo suyo", () => {
    expect(resolveTheme("system", true)).toBe("dark");
    expect(resolveTheme("system", false)).toBe("light");
    expect(resolveTheme("light", true)).toBe("light");
    expect(resolveTheme("dark", false)).toBe("dark");
  });

  it("el script de index.html (antes del primer pintado) decide lo mismo que la app, también con valores que no valen", () => {
    expect(BOOT).toContain(APPEARANCE_KEYS.theme);
    for (const dark of [true, false]) {
      fakeSystem(dark);
      for (const [theme, text, density] of [[null, null, null], ["dark", "large", "compact"], ["light", "larger", "comfortable"], ["system", "huge", "x"], ["nada", "normal", null]]) {
        localStorage.clear();
        if (theme) localStorage.setItem(APPEARANCE_KEYS.theme, theme);
        if (text) localStorage.setItem(APPEARANCE_KEYS.text, text);
        if (density) localStorage.setItem(APPEARANCE_KEYS.density, density);
        clearRoot();
        new Function(BOOT)();
        const boot = { ...root.dataset };
        clearRoot();
        applyTheme(storedTheme());
        applyTextSize(readChoice(APPEARANCE_KEYS.text, TEXT_SIZES, APPEARANCE_DEFAULTS.text));
        applyDensity(readChoice(APPEARANCE_KEYS.density, DENSITIES, APPEARANCE_DEFAULTS.density));
        expect(boot).toEqual({ ...root.dataset });
      }
    }
  });

  it("sin matchMedia ni almacenamiento (jsdom, modo privado), claro y lo de por defecto", () => {
    vi.stubGlobal("localStorage", { getItem: () => { throw new Error("bloqueado"); } });
    new Function(BOOT)();
    expect({ ...root.dataset }).toEqual({ theme: "light", text: "normal", density: "comfortable" });
    expect(storedTheme()).toBe("system");
  });

  it("con «Sistema», si el equipo cambia de modo con la app abierta, la app lo sigue; con uno elegido, no; y deja de mirar", () => {
    const system = fakeSystem(false);
    const stop = watchSystemTheme();
    system.flip(true);
    expect(root.dataset.theme).toBe("dark");
    localStorage.setItem(APPEARANCE_KEYS.theme, "light");
    system.flip(true);
    expect(root.dataset.theme).toBe("light");
    stop();
    expect(system.listeners.size).toBe(0);
  });
});
