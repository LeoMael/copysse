import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { ServerScreen } from "../ServerScreen";

const open = (bridge = createMockBridge({ delayMs: 0 })) => renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />, bridge);

describe("Servidor → Conversaciones: ver el chat guardado", () => {
  it("«Ver» baja y descifra la última versión y la enseña; Escape cierra", async () => {
    const { user, bridge } = open();
    const show = vi.spyOn(bridge, "ServerChatShow");
    await user.click(await screen.findByRole("button", { name: "Ver «Migrar el login a OAuth»" }));
    const dialog = await screen.findByRole("dialog", { name: "Migrar el login a OAuth" });
    expect(dialog).toHaveTextContent("Se baja y se descifra en este equipo solo para leerla");
    expect((await within(dialog).findAllByText("Tú")).length).toBeGreaterThan(0);
    expect(show).toHaveBeenCalledWith(expect.objectContaining({ server: "vps", team: "", tool: "claude", rev: 0, from: -1000, limit: 1000 }));
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("también una versión concreta, desde «Versiones»", async () => {
    const { user, bridge } = open();
    const show = vi.spyOn(bridge, "ServerChatShow");
    await user.click(await screen.findByRole("button", { name: /^Ver versiones de «Refactor/ }));
    const all = await screen.findAllByRole("button", { name: /^Ver la versión subida/ });
    await user.click(all[0]!);
    expect(await screen.findByRole("dialog", { name: /^Refactor del router/ })).toHaveTextContent("una anterior");
    await vi.waitFor(() => expect(show).toHaveBeenCalled());
    expect(show.mock.calls[0]![0].rev).toBeGreaterThan(0);
  });

  it("si su herramienta no deja leerlo lo dice; y el error del servidor, si no se sabía", async () => {
    const { user, unmount } = open();
    await user.click(await screen.findByRole("button", { name: "Ver «Prototipo de agente en el portátil»" }));
    expect(await screen.findByText("El chat de Antigravity no se puede leer aquí")).toBeInTheDocument();
    unmount();
    const second = open(createMockBridge({ delayMs: 0, noChats: true }));
    await second.user.click(await screen.findByRole("button", { name: "Ver «Prototipo de agente en el portátil»" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("leer el chat no está disponible para Antigravity CLI");
  });
});
