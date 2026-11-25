import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { ReceiveAccountScreen } from "./ReceiveAccountScreen";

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
  it("«Desde mi servidor» enseña la entrega más reciente ya elegida, con de dónde viene y cuándo caduca", async () => {
    const { user } = renderWithBridge(<ReceiveAccountScreen onNavigate={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "Desde mi servidor (vps)" }));
    const radio = await screen.findByRole("radio", { name: /^Claude Code · cuenta principal.*Recomendado.*Dejada desde mael@macbook hace 2 horas · Llave de acceso · caduca dentro de 22 horas/ });
    expect(radio).toBeChecked();
    expect(screen.queryByRole("radio", { name: /Codex/ })).toBeNull(); // la ya usada no sale
    expect(screen.getByRole("region", { name: "En qué cuenta se instala, paso 3, hecho" })).toHaveTextContent(/Según la entrega\s*Recomendado/);
    expect(screen.getByRole("complementary", { name: "Resumen" })).toHaveTextContent(/Servidor.*vps.*Entrega.*claude · mael@macbook/);
  });

  it("frase incorrecta: no se instala y se dice; con la buena, se instala y la entrega se borra", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveAccountScreen via="server" onNavigate={() => {}} />);
    const pull = vi.spyOn(bridge, "StartAccountPull");
    await screen.findByRole("radio", { name: /^Claude Code · cuenta principal/ });
    await user.click(screen.getByRole("button", { name: "Instalar mi cuenta" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la frase de entrega.");
    expect(pull).not.toHaveBeenCalled();
    const dialog = await install(user, "frase incorrecta");
    expect(await within(dialog).findByText(/la frase de entrega no es correcta/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await install(user, PASS);
    expect(pull).toHaveBeenLastCalledWith({ server: "vps", delivery: "d-3f9a2c1b", tool: "", account: "" }, PASS);
    expect(await screen.findByRole("heading", { name: "Tu cuenta ya está en este equipo" })).toBeInTheDocument();
    expect(screen.getByText(/Desde vps, sin navegador ni iniciar sesión/)).toBeInTheDocument();
    expect(screen.getByText("✓ La entrega se borró del servidor.")).toBeInTheDocument();
    expectNowhere(PASS);
  });

  it("sin entregas pendientes dice qué hacer en el otro equipo; sin servidor, solo el archivo", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const { unmount } = renderWithBridge(<ReceiveAccountScreen via="server" onNavigate={() => {}} />, {
      ...bridge, Deliveries: async () => [],
    });
    expect(await screen.findByText("No hay ninguna entrega pendiente en vps.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Instalar mi cuenta" })).toBeDisabled();
    unmount();
    renderWithBridge(<ReceiveAccountScreen via="server" onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noServer: true }));
    expect(await screen.findByRole("region", { name: /^El archivo/ })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Desde mi servidor/ })).toBeNull();
  });
});
