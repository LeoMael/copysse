import { screen, within } from "@testing-library/react";
import { App } from "../../App";
import { APPEARANCE_KEYS } from "../../lib/appearance";
import { LIVE_USAGE_KEY } from "../../lib/liveUsage";
import { renderWithBridge } from "../../test/render";

const root = document.documentElement;
const nav = () => within(screen.getByRole("navigation", { name: "Secciones" }));

afterEach(() => {
  delete root.dataset.theme;
  delete root.dataset.text;
  delete root.dataset.density;
});

async function openSettings() {
  const r = renderWithBridge(<App />);
  await r.user.click(nav().getByRole("button", { name: "Ajustes" }));
  await screen.findByRole("heading", { level: 1, name: "Ajustes" });
  return r;
}

describe("Ajustes", () => {
  it("se abre desde abajo del menú, aparte de las seis tareas, y la barra superior lo dice", async () => {
    await openSettings();
    expect(nav().getByRole("button", { name: "Ajustes" })).toHaveAttribute("aria-current", "page");
    expect(within(nav().getByRole("list")).queryByRole("button", { name: "Ajustes" })).toBeNull();
    expect(within(screen.getByRole("banner", { name: "Barra superior" })).getByText("Ajustes")).toBeInTheDocument();
  });

  it("por defecto: Sistema, Normal y Cómoda", async () => {
    await openSettings();
    expect(screen.getByRole("radiogroup", { name: "Tema" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: /^Sistema/ })).toBeChecked();
    expect(screen.getByRole("radio", { name: /^Normal/ })).toBeChecked();
    expect(screen.getByRole("radio", { name: /^Cómoda/ })).toBeChecked();
  });

  it("cada cambio se aplica al momento en la ventana y se recuerda (solo el valor de la lista)", async () => {
    const { user, unmount } = await openSettings();
    await user.click(screen.getByRole("radio", { name: /^Oscuro/ }));
    await user.click(screen.getByRole("radio", { name: /^Más grande/ }));
    await user.click(screen.getByRole("radio", { name: /^Compacta/ }));
    expect({ ...root.dataset }).toMatchObject({ theme: "dark", text: "larger", density: "compact" });
    expect(localStorage.getItem(APPEARANCE_KEYS.theme)).toBe("dark");
    expect(localStorage.getItem(APPEARANCE_KEYS.text)).toBe("larger");
    expect(localStorage.getItem(APPEARANCE_KEYS.density)).toBe("compact");
    await user.click(screen.getByRole("radio", { name: /^Claro/ }));
    expect(root.dataset.theme).toBe("light");
    unmount();
    await openSettings();
    expect(screen.getByRole("radio", { name: /^Claro/ })).toBeChecked();
    expect(screen.getByRole("radio", { name: /^Más grande/ })).toBeChecked();
  });

  it("Acerca de: versión, licencia y el enlace al código, que se copia (no se abre)", async () => {
    const { user } = await openSettings();
    const about = screen.getByRole("region", { name: "Acerca de" });
    expect(within(about).getByText(__APP_VERSION__)).toBeInTheDocument();
    expect(__APP_VERSION__).toMatch(/^\d+\.\d+\.\d+/);
    expect(within(about).getByText(/^MIT/)).toBeInTheDocument();
    expect(within(about).queryByRole("link")).toBeNull();
    await user.click(within(about).getByRole("button", { name: "Copiar enlace" }));
    expect(await navigator.clipboard.readText()).toBe("https://github.com/LeoMael/copysse");
  });

  it("Lo que te queda: Antigravity se consulta al pulsar (por defecto) o solo, y se recuerda", async () => {
    const { user } = await openSettings();
    const group = screen.getByRole("radiogroup", { name: "Consultar Antigravity" });
    expect(within(group).getByRole("radio", { name: /^Al pulsar/ })).toBeChecked();
    await user.click(within(group).getByRole("radio", { name: /^Automático/ }));
    expect(localStorage.getItem(LIVE_USAGE_KEY)).toBe("auto");
  });
});
