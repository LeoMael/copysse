import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { HomeScreen } from "./HomeScreen";

describe("Inicio: «Mi servidor» en «Este equipo», con su estado", () => {
  it("con servidor, lo que dice su revisión; pulsarlo abre Mi servidor", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />);
    const device = within(screen.getByRole("region", { name: "Este equipo" }));
    const row = await device.findByRole("button", { name: /^Mi servidor.*vps: tus conversaciones y tu cuenta, cifradas.*2 avisos$/ });
    await user.click(row);
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server" });
  });

  it("sin servidor, «Sin preparar»; si no responde, «Sin conexión»", async () => {
    const { unmount } = renderWithBridge(<HomeScreen onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noServer: true }));
    expect(await screen.findByRole("button", { name: /^Mi servidor.*Sin preparar$/ })).toBeInTheDocument();
    unmount();
    const bridge = createMockBridge({ delayMs: 0 });
    renderWithBridge(<HomeScreen onNavigate={() => {}} />, { ...bridge, ServerChecks: () => Promise.reject({ message: "no se pudo conectar con el servidor" }) });
    expect(await screen.findByRole("button", { name: /^Mi servidor.*Sin conexión$/ })).toBeInTheDocument();
  });
});
