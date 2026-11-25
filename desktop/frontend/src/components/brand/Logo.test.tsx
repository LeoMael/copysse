import { render } from "@testing-library/react";
import { Logo } from "./Logo";

const refOf = (value: string | null) => value?.match(/^url\(#(.+)\)$/)?.[1];

describe("Logo", () => {
  it("cada logo usa sus propios recortes y degradados (dos en la misma página no se pisan)", () => {
    const { container } = render(<><Logo /><Logo variant="badge" /><Logo variant="badge" /></>);
    const ids = [...container.querySelectorAll("clipPath, linearGradient")].map((el) => el.id);
    // mark: 2 recortes; cada badge: 2 recortes, 2 degradados de capa y el del fondo.
    expect(ids).toHaveLength(2 + 5 * 2);
    expect(new Set(ids).size).toBe(ids.length);
    for (const el of container.querySelectorAll("[clip-path], [stroke^='url('], [fill^='url(']")) {
      for (const attr of ["clip-path", "stroke", "fill"]) {
        const ref = refOf(el.getAttribute(attr));
        if (ref) expect(ids).toContain(ref);
      }
    }
  });

  it("es decorativo; la variante mark toma el color del texto", () => {
    const { container } = render(<Logo className="text-primary-text" />);
    const mark = container.querySelector('svg[data-variant="mark"]');
    expect(mark).toHaveAttribute("aria-hidden", "true");
    const strokes = [...container.querySelectorAll("path[stroke]")].map((p) => p.getAttribute("stroke"));
    expect(strokes).toEqual(["currentColor", "currentColor"]);
    expect(container.querySelector("linearGradient")).toBeNull();
  });

  it("la variante badge es el icono de la app: las dos capas violeta y azul sobre el fondo azul noche", () => {
    const { container } = render(<Logo variant="badge" />);
    const badge = container.querySelector('svg[data-variant="badge"]');
    expect(badge).toHaveAttribute("aria-hidden", "true");
    const stopsOf = (ref: string | undefined) =>
      [...container.querySelectorAll(`[id="${ref}"] stop`)].map((s) => s.getAttribute("stop-color"));
    const [upper, lower] = [...container.querySelectorAll("path[stroke]")].map((p) => refOf(p.getAttribute("stroke")));
    expect(stopsOf(upper)).toEqual(["#A47BFF", "#7148FF"]);
    expect(stopsOf(lower)).toEqual(["#3B5BFF", "#2F8DFF"]);
    expect(stopsOf(refOf(badge?.querySelector("rect")?.getAttribute("fill") ?? null))).toEqual(["#1A1846", "#0B0B24"]);
  });
});
