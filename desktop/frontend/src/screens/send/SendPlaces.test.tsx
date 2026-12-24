// Llevar y Traer con varios workspaces y lo suelto.
import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { ReceiveScreen } from "../receive/ReceiveScreen";
import { SendScreen } from "./SendScreen";

const PHRASE = "frase de lo suelto muy secreta";
const CHAT = "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6";
const many = () => createMockBridge({ delayMs: 0, manySpaces: true });
const send = (what: "chats" | "skills" | "account") => renderWithBridge(<SendScreen what={what} via="server" tool="claude" onNavigate={() => {}} />, many());
const places = async () => within(await screen.findByRole("group", { name: "Dónde" }));

describe("Llevar: a qué workspace, o suelto", () => {
  it("al que se elige; uno sin cifrar lo avisa y uno sin abrir pide antes su frase", async () => {
    const { user, bridge } = send("chats");
    const push = vi.spyOn(bridge, "StartPush");
    const at = await places();
    expect(at.getAllByRole("button").map((b) => b.textContent?.trim())).toEqual(["personal", "notas", "trabajo", "Suelto", "Grupo acme"]);
    await user.click(await screen.findByRole("checkbox", { name: /Migrar el login/ }));
    await user.click(at.getByRole("button", { name: "trabajo" }));
    expect(screen.getByRole("button", { name: "Subir 1 conversación a vps" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Abrir con tu frase…" })).toBeInTheDocument();
    await user.click(at.getByRole("button", { name: "notas" }));
    expect(screen.getByText("«notas» va sin cifrar")).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: /Migrar el login/ })).toBeChecked(); // cambiar de sitio no desmarca
    await user.click(screen.getByRole("button", { name: "Subir 1 conversación a vps" }));
    expect(push).toHaveBeenCalledWith(expect.objectContaining({ server: "vps", team: "", space: "notas", ids: [CHAT] }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("region", { name: "Terminado" })).toHaveTextContent(/Va sin cifrar/);
  });

  it("suelto con su frase y su nombre; la frase no queda en ningún sitio", async () => {
    const { user, bridge } = send("chats");
    const push = vi.spyOn(bridge, "StartLoosePush");
    await user.click(await screen.findByRole("checkbox", { name: /Migrar el login/ }));
    await user.click((await places()).getByRole("button", { name: "Suelto" }));
    await user.click(screen.getByRole("button", { name: "Subir 1 conversación a vps" }));
    expect(push).not.toHaveBeenCalled();
    await user.type(screen.getByLabelText("Frase de lo suelto"), PHRASE);
    await user.type(screen.getByLabelText("Repite la frase de lo suelto"), PHRASE);
    await user.type(screen.getByLabelText("Nombre (opcional)"), "para casa");
    await user.click(screen.getByRole("button", { name: "Subir 1 conversación a vps" }));
    expect(push).toHaveBeenCalledWith(expect.objectContaining({ server: "vps", kind: "chat", tool: "claude", ids: [CHAT], plain: false, label: "para casa" }), PHRASE);
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("region", { name: "Terminado" })).toHaveTextContent(/solo se abre con su frase/);
    expectNowhere(PHRASE);
  });

  it("libre se confirma como peligro y no lleva frase", async () => {
    const { user, bridge } = send("skills");
    const push = vi.spyOn(bridge, "StartLoosePush");
    await user.click((await places()).getByRole("button", { name: "Suelto" }));
    await user.click(await screen.findByRole("checkbox", { name: "desplegar" }));
    await user.click(screen.getByRole("radio", { name: /^Libre, sin cifrar/ }));
    await user.click(screen.getByRole("button", { name: /^Subir 1 skill/ }));
    expect(push).toHaveBeenCalledWith(expect.objectContaining({ kind: "skill", plain: true }), "");
    expect(push.mock.calls[0]![0].refs.map((r) => r.name)).toEqual(["desplegar"]);
    expect(await screen.findByRole("checkbox", { name: "Entiendo el riesgo" })).toBeInTheDocument();
  });

  it("una cuenta en un workspace sin cifrar o suelta lleva siempre su frase", async () => {
    const { user } = send("account");
    const option = () => screen.queryByRole("checkbox", { name: /^Proteger con una frase extra/ });
    const at = await places();
    expect(at.queryByRole("button", { name: "Grupo acme" })).toBeNull();
    expect(option()).toBeInTheDocument();
    await user.click(option()!); // sin frase en «personal»…
    await user.click(at.getByRole("button", { name: "notas" }));
    expect(option()).toBeNull();
    expect(screen.getByLabelText("Frase de entrega")).toBeVisible(); // …pero aquí hace falta
    await user.click(at.getByRole("button", { name: "Suelto" }));
    expect(option()).toBeNull();
    expect(screen.getByLabelText("Frase de entrega")).toBeVisible();
    expect(screen.getByLabelText("Nombre (opcional)")).toBeInTheDocument();
  });

  it("sin ningún workspace ofrece crear uno", async () => {
    renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noSpaces: true }));
    expect(await screen.findByText("Aún no tienes ningún workspace en vps")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Crear un workspace…" })).toBeInTheDocument();
  });
});

describe("Traer: de qué workspace, o suelto", () => {
  const receive = (what: "chats" | "skills" | "account") => renderWithBridge(<ReceiveScreen what={what} tab="server" onNavigate={() => {}} />, many());

  it("las conversaciones de todos, el que falta abrir y lo suelto", async () => {
    const { user, bridge } = receive("chats");
    const pull = vi.spyOn(bridge, "StartPull");
    const notas = await screen.findByRole("region", { name: "notas" });
    expect(notas).toHaveTextContent(/sin cifrar/);
    expect(within(await screen.findByRole("region", { name: "trabajo" })).getByRole("button", { name: "Abrir con tu frase…" })).toBeInTheDocument();
    const loose = screen.getByRole("region", { name: "Suelto" });
    expect(await within(loose).findByText("para el portátil")).toBeInTheDocument();
    expect(within(loose).queryByText("resumir")).toBeNull(); // es una skill
    await user.click(within(notas).getByRole("button", { name: "Traer «Notas de la reunión»" }));
    expect(pull).toHaveBeenCalledWith(expect.objectContaining({ server: "vps", team: "", space: "notas" }));
  });

  it("las skills, de un sitio cada vez", async () => {
    const { user, bridge } = receive("skills");
    const list = vi.spyOn(bridge, "ExtRemoteList");
    const from = within(await screen.findByRole("group", { name: "De dónde" }));
    await user.click(from.getByRole("button", { name: "notas" }));
    expect(await screen.findByText("Aún no hay skills guardadas allí.")).toBeInTheDocument();
    expect(list).toHaveBeenLastCalledWith("vps", "notas");
    await user.click(within(screen.getByRole("group", { name: "De dónde" })).getByRole("button", { name: "Suelto" }));
    expect(await screen.findByRole("button", { name: "Bajar «resumir»" })).toBeInTheDocument();
  });
});
