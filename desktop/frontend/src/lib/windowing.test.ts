import { rowWindow, VIRTUALIZE_FROM } from "./windowing";

describe("ventana de filas", () => {
  it("por debajo del umbral pinta todas", () => {
    expect(rowWindow(VIRTUALIZE_FROM - 1, 50, 0, 400)).toEqual({ start: 0, end: VIRTUALIZE_FROM - 1, padTop: 0, padBottom: 0 });
  });

  it("con muchas, solo las visibles más el margen, y el relleno mantiene el alto total", () => {
    const w = rowWindow(1000, 50, 5000, 400, 5);
    expect(w).toEqual({ start: 95, end: 113, padTop: 95 * 50, padBottom: (1000 - 113) * 50 });
    expect(w.padTop + (w.end - w.start) * 50 + w.padBottom).toBe(1000 * 50);
  });

  it("no se sale por los bordes", () => {
    expect(rowWindow(300, 50, -20, 400, 5)).toMatchObject({ start: 0, padTop: 0 });
    expect(rowWindow(300, 50, 999_999, 400, 5)).toMatchObject({ end: 300, padBottom: 0 });
  });
});
