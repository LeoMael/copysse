import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { ReceiveScreen } from "../receive/ReceiveScreen";

const PASS = "frase de entrega bien larga";
type User = ReturnType<typeof renderWithBridge>["user"];

async function install(user: User, pass: string) {
  await user.type(screen.getByLabelText("Frase de entrega"), pass);
  await user.click(screen.getByRole("button", { name: "Instalar mi cuenta" }));
  const dialog = await screen.findByRole("dialog", { name: "Traer mi cuenta" });
  expect(await within(dialog).findByText(/Quien tenga el servidor y las dos frases/)).toBeInTheDocument();
  await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
  await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
  return dialog;
}

describe("Traer mi cuenta desde mi servidor: la entrega pendiente y su frase", () => {
  it("«De mi servidor» → Cuenta enseña la entrega más reciente ya elegida, con de dónde viene y cuándo caduca", async () => {
    const { user } = renderWithBridge(<ReceiveScreen tab="server" onNavigate={() => {}} />);
    await user.click(await screen.findByRole("radio", { name: "Cuenta" }));
    const radio = await screen.findByRole("radio", { name: /^Claude Code · cuenta principal.*Recomendado.*Dejada desde mael@macbook hace 2 horas · Llave de acceso · caduca dentro de 22 horas/ });
    expect(radio).toBeChecked();
    expect(screen.queryByRole("radio", { name: /Codex/ })).toBeNull(); // la ya usada no sale
    expect(screen.getByRole("region", { name: "En qué cuenta se instala, paso 4, hecho" })).toHaveTextContent(/Según la entrega\s*Recomendado/);
    expect(screen.getByRole("complementary", { name: "Resumen" })).toHaveTextContent(/Servidor.*vps.*Entrega.*claude · mael@macbook/);
  });

  it("frase incorrecta: no se instala y se dice; con la buena, se instala y la entrega se borra", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveScreen what="account" tab="server" onNavigate={() => {}} />);
    const pull = vi.spyOn(bridge, "StartAccountPull");
    await screen.findByRole("radio", { name: /^Claude Code · cuenta principal/ });
    await user.click(screen.getByRole("button", { name: "Instalar mi cuenta" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la frase de entrega.");
    expect(pull).not.toHaveBeenCalled();
    const dialog = await install(user, "frase incorrecta");
    expect(await within(dialog).findByText(/la frase de entrega no es correcta/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await install(user, PASS);
    expect(pull).toHaveBeenLastCalledWith({ server: "vps", space: "personal", delivery: "d-3f9a2c1b", tool: "", account: "", noPassphrase: false }, PASS);
    expect(await screen.findByRole("heading", { name: "Tu cuenta ya está en este equipo" })).toBeInTheDocument();
    expect(screen.getByText(/Desde vps, sin navegador ni iniciar sesión/)).toBeInTheDocument();
    expect(screen.getByText("✓ La entrega se borró del servidor.")).toBeInTheDocument();
    expectNowhere(PASS);
  });

  it("una entrega sin frase no la pide: se instala con la confirmación de riesgo y sin ningún campo", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const { user, bridge } = renderWithBridge(<ReceiveScreen what="account" tab="server" delivery="dn-1" onNavigate={() => {}} />, {
      ...base, Deliveries: async () => (await base.Deliveries("vps", "personal")).map((d) => ({ ...d, id: d.state === "pending" ? "dn-1" : d.id, noPassphrase: true })),
    });
    const pull = vi.spyOn(bridge, "StartAccountPull");
    expect(await screen.findByRole("region", { name: "Frase de entrega, paso 3, hecho" })).toHaveTextContent("Esta entrega se dejó sin frase");
    expect(screen.queryByLabelText("Frase de entrega")).toBeNull();
    expect(screen.getByRole("radio", { name: /sin frase/ })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Instalar mi cuenta" }));
    expect(pull).toHaveBeenCalledWith({ server: "vps", space: "personal", delivery: "dn-1", tool: "", account: "", noPassphrase: true }, "");
    expect(screen.getByText("No se puede comprobar que sea tuya")).toBeInTheDocument();
  });

  it("una sin frase más reciente no se elige sola; si la elegida desaparece, se dice y no se pasa a otra", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const [first] = await base.Deliveries("vps", "personal");
    const evil = { ...first!, id: "dn-ajena", from: "mael@macbook", noPassphrase: true, createdAt: new Date().toISOString() };
    let list = [evil, first!];
    const { unmount } = renderWithBridge(<ReceiveScreen what="account" tab="server" onNavigate={() => {}} />, { ...base, Deliveries: async () => list });
    expect(await screen.findByText(/La más reciente va sin frase, así que no se elige sola/)).toBeInTheDocument();
    for (const r of await screen.findAllByRole("radio", { name: /cuenta principal/ })) expect(r).not.toBeChecked();
    expect(screen.getByRole("button", { name: "Instalar mi cuenta" })).toBeDisabled();
    unmount();

    list = [first!];
    const second = renderWithBridge(<ReceiveScreen what="account" tab="server" onNavigate={() => {}} />, { ...base, Deliveries: async () => list });
    expect(await screen.findByRole("radio", { name: /cuenta principal/ })).toBeChecked();
    list = [evil]; // al fallar la instalación se vuelve a mirar, y ya no está
    const dialog = await install(second.user, "frase incorrecta");
    await second.user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText(/La entrega que elegiste ya no está pendiente/)).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: /sin frase/ })).not.toBeChecked();
    expect(screen.getByRole("button", { name: "Instalar mi cuenta" })).toBeDisabled();
  });

  it("llega con la entrega elegida en Servidor → Cuentas; si ya no está pendiente, lo dice", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const [first] = await base.Deliveries("vps", "personal");
    const two = async () => [first!, { ...first!, id: "d-vieja", from: "mael@viejo", createdAt: "2026-01-01T10:00:00Z" }];
    const { unmount } = renderWithBridge(<ReceiveScreen what="account" tab="server" fromServer="vps" delivery="d-vieja" onNavigate={() => {}} />, { ...base, Deliveries: two });
    expect(await screen.findByRole("radio", { name: /mael@viejo/ })).toBeChecked();
    expect(screen.queryByText(/ya no está pendiente/)).toBeNull();
    unmount();
    renderWithBridge(<ReceiveScreen what="account" tab="server" delivery="d-borrada" onNavigate={() => {}} />, { ...base, Deliveries: two });
    expect(await screen.findByText(/La entrega que elegiste ya no está pendiente/)).toBeInTheDocument();
  });

  it("sin entregas pendientes dice qué hacer en el otro equipo; solo con grupos, que hace falta uno tuyo", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const { unmount } = renderWithBridge(<ReceiveScreen what="account" tab="server" onNavigate={() => {}} />, {
      ...bridge, Deliveries: async () => [],
    });
    expect(await screen.findByText("No hay ninguna entrega pendiente en vps.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Instalar mi cuenta" })).toBeDisabled();
    unmount();
    renderWithBridge(<ReceiveScreen what="account" tab="server" onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noServer: true }));
    expect(await screen.findByText("Aquí hace falta un servidor tuyo.")).toBeInTheDocument();
  });
});
