import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import type { Delivery } from "../../../bridge/serverTypes";
import { renderWithBridge } from "../../../test/render";
import { ServerScreen } from "../ServerScreen";

const HOUR = 3_600_000;
const iso = (ms: number) => new Date(Date.now() + ms).toISOString();
const PENDING: Delivery = { id: "d-1", space: "personal", tool: "claude", account: "default", mode: "token", from: "mael@macbook", createdAt: iso(-2 * HOUR), expiresAt: iso(22 * HOUR), keep: false,
  state: "pending", usedBy: "" };

function render(list?: Delivery[], onNavigate = () => {}) {
  const base = createMockBridge({ delayMs: 0 });
  return renderWithBridge(<ServerScreen tab="accounts" onNavigate={onNavigate} />, list ? { ...base, Deliveries: async () => list } : base);
}

describe("Servidor → Cuentas", () => {
  it("cada una dice herramienta, cuenta, equipo, fecha, caducidad, estado y si lleva frase; las pendientes, primero", async () => {
    render([{ ...PENDING, id: "d-3", tool: "codex", account: "trabajo", mode: "creds", state: "expired", createdAt: iso(-HOUR), expiresAt: iso(-60_000) },
      { ...PENDING, id: "d-2", state: "consumed", usedBy: "mael@otro", keep: true }, { ...PENDING, id: "dn-1", noPassphrase: true }]);
    const rows = within(await screen.findByRole("list", { name: "Cuentas subidas" })).getAllByRole("listitem");
    expect(rows).toHaveLength(3);
    expect(rows[0]).toHaveTextContent(/Claude Code · cuenta principal.*Llave de acceso · dejada desde mael@macbook hace 2 horas.*Caduca dentro de 2\d horas.*Sin frase.*Pendiente/);
    expect(rows[1]).toHaveTextContent(/Codex · cuenta trabajo.*Copiar mi sesión.*Caducó hace 1 minuto.*Con frase.*Caducada/);
    expect(rows[2]).toHaveTextContent(/vale para varios equipos · instalada en mael@otro.*Usada/);
    expect(within(rows[1]!).queryByRole("button", { name: /^Bajar a este equipo/ })).toBeNull();
  });

  it("«Bajar a este equipo» va a Traer con esa entrega y ese servidor", async () => {
    const onNavigate = vi.fn();
    const { user } = render(undefined, onNavigate);
    await user.click(await screen.findByRole("button", { name: "Bajar a este equipo: Claude Code · cuenta principal, de mael@macbook" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "receive", tab: "server", what: "account", fromServer: "vps", space: "personal", delivery: "d-3f9a2c1b" });
  });

  it("«Quitar» lo confirma el backend y la lista se actualiza", async () => {
    const { user, bridge } = render();
    const remove = vi.spyOn(bridge, "StartDeliveryRemove");
    await user.click(await screen.findByRole("button", { name: /^Quitar del servidor: Claude Code/ }));
    expect(remove).toHaveBeenCalledWith("vps", "d-3f9a2c1b");
    const dialog = await screen.findByRole("dialog", { name: "Quitar la cuenta del servidor" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(screen.queryByRole("button", { name: /^Quitar del servidor: Claude Code/ })).toBeNull();
    expect(screen.getByRole("button", { name: /^Quitar del servidor: Codex/ })).toBeInTheDocument();
  });

  it("sin ninguna lleva a Llevar; si no se puede mirar, lo dice; solo con grupos, hace falta uno tuyo", async () => {
    const onNavigate = vi.fn();
    const { user, unmount } = render([], onNavigate);
    await user.click(await screen.findByRole("button", { name: "Subir una cuenta" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "send", what: "account", via: "server", space: "personal" });
    unmount();
    const failing = { ...createMockBridge({ delayMs: 0 }), Deliveries: () => Promise.reject({ message: "Sin conexión con vps." }) };
    const second = renderWithBridge(<ServerScreen tab="accounts" onNavigate={() => {}} />, failing);
    expect(await screen.findByRole("alert")).toHaveTextContent(/Sin conexión con vps.*Volver a mirar/);
    second.unmount();
    renderWithBridge(<ServerScreen tab="accounts" onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noServer: true }));
    expect(await screen.findByText("Aquí hace falta un servidor tuyo.")).toBeInTheDocument();
  });
});
