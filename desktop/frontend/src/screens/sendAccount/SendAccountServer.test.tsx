import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { selectOption } from "../../test/ui";
import { SendAccountScreen } from "./SendAccountScreen";

const PASS = "frase de entrega bien larga";
type User = ReturnType<typeof renderWithBridge>["user"];

async function typeDelivery(user: User, a: string, b = a) {
  await user.type(screen.getByLabelText("Frase de entrega"), a);
  await user.type(screen.getByLabelText("Repite la frase de entrega"), b);
}

async function acceptRisk(user: User, dialog: HTMLElement, text: RegExp) {
  expect(await within(dialog).findByText(text)).toBeInTheDocument();
  await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
  await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
}

describe("Llevar mi cuenta por mi servidor: frase de entrega, caducidad y un solo uso", () => {
  it("desde Mi servidor empieza en «Por mi servidor»: un solo uso, la rotación y la llave recomendada", async () => {
    const { user } = renderWithBridge(<SendAccountScreen tool="claude" via="server" onNavigate={() => {}} />);
    const dest = await screen.findByRole("region", { name: /^Por tu servidor y frase de entrega/ });
    expect(within(dest).getByRole("button", { name: "Por mi servidor (vps)" })).toHaveAttribute("aria-pressed", "true");
    expect(within(dest).queryByText("Dónde se guarda")).toBeNull();
    expect(dest).toHaveTextContent(/Un solo uso.*se borra en cuanto la instalas en otro equipo/);
    expect(dest).toHaveTextContent(/el otro se quedará fuera/);
    expect(within(dest).queryByRole("button", { name: /Enviar directo por SSH/ })).toBeNull();
    expect(screen.getByRole("combobox", { name: "Caduca en" })).toHaveTextContent("24 horas");
    await user.click(within(dest).getByRole("button", { name: "Usar la llave de acceso" }));
    expect(screen.getByRole("region", { name: "Cómo llevarla, paso 2, hecho" })).toHaveTextContent("Llave de acceso");
    // Sin llave guardada, primero se crea; la entrega espera (en gris).
    expect(await screen.findByRole("region", { name: "Crear la llave, paso 3, en curso" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Por tu servidor y frase de entrega, paso 4, pendiente" })).toBeInTheDocument();
    expect(screen.getByRole("complementary", { name: "Resumen" })).toHaveTextContent(/Servidor.*vps.*Desde mi servidor/);
  });

  it("deja la sesión con dos confirmaciones de peligro; la frase no queda en ningún sitio y el éxito dice qué hacer allí", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountScreen tool="claude" via="server" onNavigate={() => {}} />);
    const push = vi.spyOn(bridge, "StartAccountPush");
    await screen.findByRole("region", { name: /^Por tu servidor y frase de entrega/ });
    await selectOption(user, "Caduca en", "6 horas");
    await typeDelivery(user, "corta");
    await user.click(screen.getByRole("button", { name: "Dejarla en mi servidor" }));
    expect(screen.getByRole("alert")).toHaveTextContent("La frase de entrega necesita 12 caracteres como mínimo.");
    expect(push).not.toHaveBeenCalled();
    await user.clear(screen.getByLabelText("Frase de entrega"));
    await user.clear(screen.getByLabelText("Repite la frase de entrega"));
    await typeDelivery(user, PASS);
    await user.click(screen.getByRole("button", { name: "Dejarla en mi servidor" }));
    expect(push).toHaveBeenCalledWith({ server: "vps", tool: "claude", account: "personal", mode: "creds", ttlHours: 6, keep: false }, PASS);
    const dialog = await screen.findByRole("dialog", { name: "Llevar mi cuenta" });
    await acceptRisk(user, dialog, /Quien tenga el servidor y las dos frases/);
    await acceptRisk(user, dialog, /cuando uno de los dos equipos renueve la sesión/);
    expect(await screen.findByRole("heading", { name: "Tu sesión te espera en vps" })).toBeInTheDocument();
    expect(screen.getByText(/Caduca en 6 horas y sirve una sola vez/)).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "En el otro equipo" })).toHaveTextContent(/Traer mi cuenta → Desde mi servidor/);
    expectNowhere(PASS);
  });

  it("con la llave ya guardada, la entrega va con ella: lo recomendado, sin aviso de rotación", async () => {
    const { user } = renderWithBridge(<SendAccountScreen tool="claude" account="trabajo" via="server" onNavigate={() => {}} />);
    const dest = await screen.findByRole("region", { name: /^Por tu servidor y frase de entrega/ });
    await user.click(within(dest).getByRole("button", { name: "Usar la llave de acceso" }));
    const after = await screen.findByRole("region", { name: "Por tu servidor y frase de entrega, paso 4, en curso" });
    expect(after).toHaveTextContent("Se entrega la llave de acceso: lo recomendado para el servidor.");
    expect(after).not.toHaveTextContent(/el otro se quedará fuera/);
  });

  it("sin servidor no se ofrece: archivo cifrado como siempre", async () => {
    renderWithBridge(<SendAccountScreen tool="claude" via="server" onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noServer: true }));
    expect(await screen.findByRole("region", { name: /^Archivo cifrado y frase de paso/ })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Por mi servidor/ })).toBeNull();
    expect(screen.getByRole("button", { name: "Crear archivo cifrado" })).toBeInTheDocument();
  });
});
