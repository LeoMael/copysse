import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { FakeObserver, fireResize, observing, resetObservers } from "../../test/fakeObserver";
import { Detail } from "./Detail";
import { SplitView } from "./SplitView";

let width = 0;
const resize = (to: number) => { width = to; fireResize(); };

beforeEach(() => {
  resetObservers();
  width = 0;
  vi.stubGlobal("ResizeObserver", FakeObserver);
  vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockImplementation(() => width);
});
afterEach(() => { vi.unstubAllGlobals(); });

function Screen() {
  const [open, setOpen] = useState(false);
  return (
    <SplitView empty="Elige una.">
      <button type="button" onClick={() => setOpen(true)}>Ver</button>
      {open && <Detail title="La ficha" footer={<span>pie</span>} onClose={() => setOpen(false)}><p data-autofocus="" tabIndex={-1}>contenido</p></Detail>}
    </SplitView>
  );
}

describe("lista y detalle", () => {
  it("con sitio se abre al lado, sin bloquear la lista; Escape lo cierra y el foco vuelve", async () => {
    const user = userEvent.setup();
    render(<Screen />);
    resize(1400);
    await user.click(screen.getByRole("button", { name: "Ver" }));
    const pane = screen.getByRole("region", { name: "La ficha" });
    expect(pane).toHaveTextContent("contenido");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByText("contenido")).toHaveFocus();
    expect(screen.getByRole("button", { name: "Ver" })).toBeEnabled();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("region", { name: "La ficha" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Ver" })).toHaveFocus();
  });

  it("al redimensionar pasa de panel a diálogo y al revés, sin cerrarse", async () => {
    const user = userEvent.setup();
    render(<Screen />);
    await user.click(screen.getByRole("button", { name: "Ver" }));
    expect(screen.getByRole("dialog", { name: "La ficha" })).toBeInTheDocument();
    resize(1400);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByRole("region", { name: "La ficha" })).toBeInTheDocument();
    resize(900);
    expect(screen.getByRole("dialog", { name: "La ficha" })).toBeInTheDocument();
  });

  it("al desmontar deja de mirar el tamaño", () => {
    const { unmount } = render(<Screen />);
    expect(observing()).toBe(1);
    unmount();
    expect(observing()).toBe(0);
  });
});
