import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { HomeScreen } from "./HomeScreen";

describe("Inicio: «En el servidor», el trabajo que sigue en tu servidor", () => {
  it("cada trabajo con su estado, la última actividad, el comando para verlo y «Traer de vuelta»", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />);
    const region = await screen.findByRole("region", { name: "En el servidor" });
    const web = within(region).getByRole("group", { name: "web en vps" });
    expect(web).toHaveTextContent("«Refactor del router»");
    expect(web).toHaveTextContent("En marcha");
    expect(web).toHaveTextContent("en marcha desde hace 2 h · 5 archivos cambiados");
    expect(web).toHaveTextContent(/última actividad hace 3 minutos/);
    expect(within(web).getByRole("button", { name: "Copiar comando para verlo" })).toBeInTheDocument();
    expect(within(region).getByRole("group", { name: "movil en vps" })).toHaveTextContent("Terminó");
    await user.click(within(web).getByRole("button", { name: "Traer de vuelta web" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "handoff", handoff: "h-20261126-0830-9f2e" });
  });

  it("uno ya traído que dejó el servidor como estaba (kept) lo dice y se puede traer otra vez para limpiarlo", async () => {
    const onNavigate = vi.fn();
    const bridge = createMockBridge({ delayMs: 0 });
    const list = await bridge.HandoffStatus();
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />,
      { ...bridge, HandoffStatus: () => Promise.resolve(list.map((h) => (h.project === "movil" ? { ...h, kept: true } : h))) });
    const movil = await screen.findByRole("group", { name: "movil en vps" });
    expect(movil).toHaveTextContent(/Ya lo trajiste, pero el servidor se quedó como estaba.*tráelo otra vez para traer lo nuevo y limpiarlo/);
    expect(screen.getByRole("group", { name: "web en vps" })).not.toHaveTextContent("Ya lo trajiste");
    await user.click(within(movil).getByRole("button", { name: "Traer de vuelta movil" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "handoff", handoff: "h-20261125-1810-41c7" });
  });

  it("sin trabajo en el servidor no sale; si no se pudo mirar, lo dice en una línea", async () => {
    const { unmount } = renderWithBridge(<HomeScreen onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noHandoffs: true }));
    await screen.findByRole("region", { name: "Tus cuentas" });
    await new Promise((r) => setTimeout(r, 10));
    expect(screen.queryByRole("region", { name: "En el servidor" })).not.toBeInTheDocument();
    unmount();
    const bridge = createMockBridge({ delayMs: 0 });
    renderWithBridge(<HomeScreen onNavigate={() => {}} />, { ...bridge, HandoffStatus: () => Promise.reject({ message: "no se pudo leer el estado" }) });
    expect(await screen.findByRole("alert")).toHaveTextContent("No se pudo mirar el trabajo que tienes en el servidor: no se pudo leer el estado");
  });
});
