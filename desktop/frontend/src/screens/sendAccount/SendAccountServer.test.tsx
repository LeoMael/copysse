import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { selectOption } from "../../test/ui";
import { SendScreen } from "../send/SendScreen";
import { EMPTY_SEND } from "./sendForm";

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
  it("con destino «Mi servidor»: un solo uso, la rotación y la llave recomendada", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />);
    const dest = await screen.findByRole("region", { name: /^Por tu servidor y frase de entrega/ });
    expect(screen.getByRole("radio", { name: /^Mi servidor \(vps\)/ })).toBeChecked();
    expect(within(dest).queryByText("Dónde se guarda")).toBeNull();
    expect(dest).toHaveTextContent(/Un solo uso.*se borra en cuanto la instalas en otro equipo/);
    expect(dest).toHaveTextContent(/el otro se quedará fuera/);
    expect(screen.getByRole("combobox", { name: "Caduca en" })).toHaveTextContent("24 horas");
    await user.click(within(dest).getByRole("button", { name: "Usar la llave de acceso" }));
    expect(screen.getByRole("region", { name: "Cómo llevarla, paso 4, hecho" })).toHaveTextContent("Llave de acceso");
    // Sin llave guardada, primero se crea; la entrega espera (en gris).
    expect(await screen.findByRole("region", { name: "Crear la llave, paso 5, en curso" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Por tu servidor y frase de entrega, paso 6, pendiente" })).toBeInTheDocument();
    expect(screen.getByRole("complementary", { name: "Resumen" })).toHaveTextContent(/Servidor.*vps · personal.*De mi servidor/);
  });

  it("deja la sesión con dos confirmaciones de peligro; la frase no queda en ningún sitio y el éxito dice qué hacer allí", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />);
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
    expect(push).toHaveBeenCalledWith({ server: "vps", space: "personal", tool: "claude", account: "personal", mode: "creds", ttlHours: 6, keep: false, noPassphrase: false }, PASS);
    const dialog = await screen.findByRole("dialog", { name: "Llevar mi cuenta" });
    await acceptRisk(user, dialog, /Quien tenga el servidor y las dos frases/);
    await acceptRisk(user, dialog, /cuando uno de los dos equipos renueve la sesión/);
    expect(await screen.findByRole("heading", { name: "Tu sesión te espera en vps" })).toBeInTheDocument();
    expect(screen.getByText(/Caduca en 6 horas y sirve una sola vez/)).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "En el otro equipo" })).toHaveTextContent(/Traer → De mi servidor → Cuenta/);
    expectNowhere(PASS);
  });

  it("la frase extra está ENCENDIDA por defecto: sin tocar nada, se pide y va con ella", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />);
    const push = vi.spyOn(bridge, "StartAccountPush");
    expect(EMPTY_SEND.phrase).toBe(true);
    expect(await screen.findByRole("checkbox", { name: "Proteger con una frase extra (recomendado)" })).toBeChecked();
    expect(screen.getByLabelText("Frase de entrega")).toBeVisible();
    await user.click(screen.getByRole("button", { name: "Dejarla en mi servidor" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la frase de entrega.");
    expect(push).not.toHaveBeenCalled();
    await typeDelivery(user, PASS);
    await user.click(screen.getByRole("button", { name: "Dejarla en mi servidor" }));
    expect(push).toHaveBeenCalledWith(expect.objectContaining({ noPassphrase: false }), PASS);
  });

  it("al quitar la frase dice lo que se pierde, vacía lo escrito y pide la confirmación de peligro", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />);
    const push = vi.spyOn(bridge, "StartAccountPush");
    const option = await screen.findByRole("checkbox", { name: "Proteger con una frase extra (recomendado)" });
    await typeDelivery(user, PASS);
    await user.click(option);
    const dest = screen.getByRole("region", { name: /^Por tu servidor, sin frase/ });
    expect(dest).toHaveTextContent(/se pierde la segunda cerradura.*cualquiera de tus equipos conectados/);
    expect(within(dest).queryAllByDisplayValue(PASS)).toHaveLength(0);
    for (const field of dest.querySelectorAll("input[type=password]")) expect(field).not.toBeVisible();
    await user.click(screen.getByRole("button", { name: "Dejarla en mi servidor" }));
    expect(push).toHaveBeenCalledWith({ server: "vps", space: "personal", tool: "claude", account: "personal", mode: "creds", ttlHours: 24, keep: false, noPassphrase: true }, "");
    const dialog = await screen.findByRole("dialog", { name: "Llevar mi cuenta" });
    await acceptRisk(user, dialog, /Va sin frase de entrega/);
    expect(await within(dialog).findByText("Lo que se pierde")).toBeInTheDocument();
    await acceptRisk(user, dialog, /se pierde la segunda cerradura/);
    await acceptRisk(user, dialog, /cuando uno de los dos equipos renueve la sesión/);
    expect(await screen.findByText(/se instala sin frase, desde un equipo tuyo ya conectado/)).toBeInTheDocument();
    expectNowhere(PASS);
  });

  it("apagar la frase del servidor no la quita del archivo cifrado", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />);
    await user.click(await screen.findByRole("checkbox", { name: "Proteger con una frase extra (recomendado)" }));
    await user.click(screen.getByRole("radio", { name: /^Archivo/ }));
    expect(screen.queryByRole("checkbox", { name: /frase extra/ })).toBeNull();
    expect(screen.getByLabelText("Frase de paso")).toBeVisible();
    await user.click(screen.getByRole("button", { name: "Crear archivo cifrado" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la frase de paso.");
  });

  it("con la llave ya guardada, la entrega va con ella: lo recomendado, sin aviso de rotación", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="server" tool="claude" account="trabajo" onNavigate={() => {}} />);
    const dest = await screen.findByRole("region", { name: /^Por tu servidor y frase de entrega/ });
    await user.click(within(dest).getByRole("button", { name: "Usar la llave de acceso" }));
    const after = await screen.findByRole("region", { name: "Por tu servidor y frase de entrega, paso 6, en curso" });
    expect(after).toHaveTextContent("Se entrega la llave de acceso: lo recomendado para el servidor.");
    expect(after).not.toHaveTextContent(/el otro se quedará fuera/);
  });

  it("sin servidor no se ofrece: archivo cifrado como siempre", async () => {
    renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noServer: true }));
    expect(await screen.findByRole("region", { name: /^Archivo cifrado y frase de paso/ })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: /^Mi servidor/ })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Crear archivo cifrado" })).toBeInTheDocument();
  });
});
