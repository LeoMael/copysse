import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { expectNowhere } from "../../../test/secrets";
import { ServerNav } from "../../../test/serverNav";

const PHRASE = "frase del workspace muy secreta";
type User = ReturnType<typeof renderWithBridge>["user"];

function open(bridge = createMockBridge({ delayMs: 0, manySpaces: true })) {
  return renderWithBridge(<ServerNav start={{ tab: "spaces" }} />, bridge);
}

const rows = async () => within(await screen.findByRole("list", { name: "Workspaces" })).getAllByRole("listitem");

async function acceptRisk(user: User) {
  await user.click(await screen.findByRole("checkbox", { name: "Entiendo el riesgo" }));
  await user.click(screen.getByRole("button", { name: "Sí, continuar" }));
}

describe("Servidor → Workspaces", () => {
  it("cada uno dice si va con frase, si aquí está abierto, cuánto hay y cuál es el último usado", async () => {
    open();
    const [personal, notas, trabajo] = await rows();
    expect(personal).toHaveTextContent(/^personalEl último usado6 conversaciones.*Con frase/);
    expect(notas).toHaveTextContent(/^notas2 conversaciones.*Sin cifrar/);
    expect(trabajo).toHaveTextContent(/Sin abrir aquí/);
    expect(within(trabajo!).queryByRole("button", { name: /^Ver/ })).toBeNull();
  });

  it("crear con frase: el nombre, la frase dos veces, y no queda en ningún sitio", async () => {
    const { user, bridge } = open(createMockBridge({ delayMs: 0, noSpaces: true }));
    const start = vi.spyOn(bridge, "StartWorkspaceNew");
    await user.click(await screen.findByRole("button", { name: "Crear un workspace" }));
    const dialog = await screen.findByRole("dialog", { name: "Crear un workspace" });
    await user.type(within(dialog).getByLabelText("Nombre"), "Mis cosas");
    await user.click(within(dialog).getByRole("button", { name: "Crear" }));
    expect(within(dialog).getByText(/Escríbelo con minúsculas/)).toBeInTheDocument();
    await user.clear(within(dialog).getByLabelText("Nombre"));
    await user.type(within(dialog).getByLabelText("Nombre"), "trabajo");
    await user.type(within(dialog).getByLabelText("Frase del workspace"), PHRASE);
    await user.type(within(dialog).getByLabelText("Repite la frase del workspace"), PHRASE);
    await user.click(within(dialog).getByRole("button", { name: "Crear" }));
    expect(start).toHaveBeenCalledWith("vps", "trabajo", true, PHRASE);
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect((await rows())[0]).toHaveTextContent(/^trabajoEl último usado/);
    expectNowhere(PHRASE);
  });

  it("sin cifrar: el riesgo en rojo y la confirmación de peligro, sin pedir frase", async () => {
    const { user, bridge } = open();
    const start = vi.spyOn(bridge, "StartWorkspaceNew");
    await user.click(await screen.findByRole("button", { name: "Crear un workspace" }));
    const dialog = await screen.findByRole("dialog", { name: "Crear un workspace" });
    await user.type(within(dialog).getByLabelText("Nombre"), "abierto");
    await user.click(within(dialog).getByRole("radio", { name: /^Sin cifrar/ }));
    expect(within(dialog).getByText("Sin cifrar: el servidor puede leerlo todo")).toBeInTheDocument();
    expect(within(dialog).queryByLabelText("Frase del workspace")).toBeNull();
    await user.click(within(dialog).getByRole("button", { name: "Crear" }));
    expect(start).toHaveBeenCalledWith("vps", "abierto", false, "");
    await acceptRisk(user);
    expect(await screen.findByText(/Workspace abierto creado en vps \(SIN CIFRAR\)/)).toBeInTheDocument();
  });

  it("abrir con una frase que no es lo dice y deja volver a intentarlo", async () => {
    const { user } = open();
    const enter = async (phrase: string) => {
      const dialog = await screen.findByRole("dialog", { name: "Abrir «trabajo»" });
      await user.type(within(dialog).getByLabelText("Frase del workspace"), phrase);
      await user.click(within(dialog).getByRole("button", { name: "Abrir" }));
    };
    await user.click(await screen.findByRole("button", { name: "Abrir «trabajo» con tu frase" }));
    await user.click(await screen.findByRole("button", { name: "Abrir" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la frase del workspace.");
    await enter("frase incorrecta");
    expect(await screen.findByText(/esa no es la frase/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Cerrar" }));
    await enter(PHRASE);
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect((await rows())[2]).toHaveTextContent(/El último usado.*Con frase/);
    expectNowhere(PHRASE);
  });

  it("uno que cambió en el servidor avisa y no se ofrece usarlo", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const list = await base.Workspaces("vps", true);
    open({ ...base, Workspaces: async () => ({ ...list, workspaces: [{ ...list.workspaces[0]!, encrypted: false, open: false, downgraded: true }] }) });
    const [row] = await rows();
    expect(row).toHaveTextContent(/ahora sale sin cifrar: copysse no lo usa/);
    expect(within(row!).getAllByRole("button")).toHaveLength(1); // solo borrarlo
  });

  it("borrar es peligro", async () => {
    const { user, bridge } = open();
    const rm = vi.spyOn(bridge, "StartWorkspaceRemove");
    await user.click(await screen.findByRole("button", { name: "Borrar «notas»" }));
    expect(rm).toHaveBeenCalledWith("vps", "notas");
    await acceptRisk(user);
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect((await rows()).map((r) => r.getAttribute("aria-label"))).toEqual(["personal", "trabajo"]);
  });
});

describe("Lo suelto", () => {
  it("de una con frase no se sabe más que su nombre; bajarla pide su frase y da el comando para seguirla", async () => {
    const { user, bridge } = open();
    const pull = vi.spyOn(bridge, "StartLoosePull");
    const list = await screen.findByRole("list", { name: "Suelto en el servidor" });
    const [chat, skill] = within(list).getAllByRole("listitem");
    expect(chat).toHaveTextContent(/^para el portátilConversación · .*Con frase/);
    expect(skill).toHaveTextContent(/^resumirSkill · Claude Code · de mael@macbook.*Sin cifrar/);
    await user.click(within(chat!).getByRole("button", { name: "Bajar «para el portátil»" }));
    await user.click(await screen.findByRole("button", { name: "Bajar…" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta su frase.");
    await user.type(screen.getByLabelText("Su frase"), PHRASE);
    await user.click(screen.getByRole("button", { name: "Bajar…" }));
    expect(pull).toHaveBeenCalledWith({ server: "vps", id: "l-7c1d9a40", tool: "", account: "", cwd: "", replace: false, allowPlugin: false }, PHRASE);
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByText(/claude --resume/)).toBeInTheDocument();
    expectNowhere(PHRASE);
  });

  it("una libre avisa de que pudo cambiarse; borrarla es peligro", async () => {
    const { user, bridge } = open();
    const rm = vi.spyOn(bridge, "StartLooseRemove");
    await user.click(await screen.findByRole("button", { name: "Bajar «resumir»" }));
    expect(await screen.findByText(/pudo cambiarla/)).toBeInTheDocument();
    expect(screen.queryByLabelText("Su frase")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Cancelar" }));
    await user.click(screen.getByRole("button", { name: "Borrar «resumir»" }));
    expect(rm).toHaveBeenCalledWith("vps", ["l-19be77f2"]);
    await acceptRisk(user);
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect(screen.queryByRole("button", { name: "Bajar «resumir»" })).toBeNull();
  });
});
