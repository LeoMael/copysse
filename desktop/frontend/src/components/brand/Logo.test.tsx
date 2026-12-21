import { render } from "@testing-library/react";
import { Logo } from "./Logo";

const refOf = (value: string | null) => value?.match(/^url\(#(.+)\)$/)?.[1];

describe("Logo", () => {
  it("cada logo usa sus propios recortes, máscaras, filtros y degradados (dos en la misma página no se pisan)", () => {
    const { container } = render(<><Logo /><Logo variant="badge" /><Logo variant="badge" /></>);
    const ids = [...container.querySelectorAll("clipPath, linearGradient, mask, filter")].map((el) => el.id);
    // mark: 1 máscara; cada badge: 5 degradados (cintas, pliegue y media luna), 1 recorte, 1 filtro y el degradado del fondo.
    expect(ids).toHaveLength(1 + 8 * 2);
    expect(new Set(ids).size).toBe(ids.length);
    for (const el of container.querySelectorAll("[clip-path], [mask], [filter], [fill^='url(']")) {
      for (const attr of ["clip-path", "mask", "filter", "fill"]) {
        const ref = refOf(el.getAttribute(attr));
        if (ref) expect(ids).toContain(ref);
      }
    }
  });

  it("es decorativo; la variante mark toma el color del texto", () => {
    const { container } = render(<Logo className="text-primary-text" />);
    const mark = container.querySelector('svg[data-variant="mark"]');
    expect(mark).toHaveAttribute("aria-hidden", "true");
    // Las tres cintas, fuera de la máscara.
    const fills = [...container.querySelectorAll("svg > path")].map((p) => p.getAttribute("fill"));
    expect(fills).toEqual(["currentColor", "currentColor", "currentColor"]);
    expect(container.querySelector("linearGradient")).toBeNull();
  });

  it("la variante badge es el icono de la app: cinta violeta y C azul de dos capas (con pliegue y media luna) sobre el fondo azul noche", () => {
    const { container } = render(<Logo variant="badge" />);
    const badge = container.querySelector('svg[data-variant="badge"]');
    expect(badge).toHaveAttribute("aria-hidden", "true");
    const stopsOf = (ref: string | undefined) =>
      [...container.querySelectorAll(`[id="${ref}"] stop`)].map((s) => s.getAttribute("stop-color"));
    const ribbons = [...container.querySelectorAll("path[fill^='url(']")].map((p) => stopsOf(refOf(p.getAttribute("fill"))));
    expect(ribbons).toEqual([["#9466FF", "#7A49FB"], ["#1C4CEE", "#3A9DFF"], ["#1235D6", "#2152F1"], ["#2556F2", "#121E66"], ["#2B69F6", "#3DA4FF"]]);
    expect(stopsOf(refOf(badge?.querySelector("rect")?.getAttribute("fill") ?? null))).toEqual(["#1A1846", "#0B0B24"]);
  });
});
