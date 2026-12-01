import { render, screen } from "@testing-library/react";
import { FakeObserver, fireResize, observing, resetObservers } from "../test/fakeObserver";
import { useRowWindow } from "./useRowWindow";

function Rows() {
  const { attach, ...win } = useRowWindow(1000, 4, 160);
  return <div ref={attach} data-testid="box" data-rows={win.end - win.start} data-height={win.rowHeight} />;
}

describe("filas visibles", () => {
  beforeEach(() => { resetObservers(); vi.stubGlobal("ResizeObserver", FakeObserver); });
  afterEach(() => { vi.unstubAllGlobals(); document.documentElement.style.fontSize = ""; });

  it("al agrandar la ventana pinta más filas, con el alto de la letra de ahora, y al desmontar deja de mirar", () => {
    const height = vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockReturnValue(160);
    const { unmount } = render(<Rows />);
    const box = screen.getByTestId("box");
    const before = Number(box.dataset.rows);
    height.mockReturnValue(1600);
    document.documentElement.style.fontSize = "20px";
    fireResize();
    expect(Number(box.dataset.rows)).toBeGreaterThan(before);
    expect(box.dataset.height).toBe("80");
    unmount();
    expect(observing()).toBe(0);
  });
});
