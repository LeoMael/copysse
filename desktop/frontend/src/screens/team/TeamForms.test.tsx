import { screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { ServerNav } from "../../test/serverNav";

const PHRASE = "frase del grupo bien larga 7";
type User = ReturnType<typeof renderWithBridge>["user"];

async function open(user: User, button: "Crear grupo" | "Unirme a un grupo") {
  await screen.findByRole("region", { name: "Grupo acme" });
  await user.click(screen.getAllByRole("button", { name: button })[0]!);
}

describe("Grupo: crear un grupo y unirse", () => {
  it("crear: el administrador una vez, el nombre y la frase dos veces; dos confirmaciones de peligro y el éxito con lo siguiente", async () => {
    const onNavigate = vi.fn();
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} onNavigate={onNavigate} />);
    const init = vi.spyOn(bridge, "StartTeamInit");
    await open(user, "Crear grupo");
    const bar = screen.getByRole("group", { name: "Acciones" });
    expect(bar).toHaveTextContent("Escribe el administrador del servidor.");
    await user.type(screen.getByLabelText("Administrador del servidor (usuario@equipo)"), "root@vps.example.com");
    await user.type(screen.getByLabelText("Nombre del grupo"), "web");
    expect(screen.getByRole("region", { name: /Qué hará copysse/ })).toHaveTextContent(/usuario copysse-web, sin contraseña y sin sudo/);
    await user.type(screen.getByLabelText("Frase del grupo"), PHRASE);
    await user.type(screen.getByLabelText("Repite la frase del grupo"), PHRASE);
    await user.click(within(bar).getByRole("button", { name: "Crear grupo" }));
    expect(init).toHaveBeenCalledWith({ team: "web", name: "", admin: "root@vps.example.com", server: "" }, PHRASE);
    expectNowhere(PHRASE);
    const dialog = await screen.findByRole("dialog", { name: "Crear el grupo" });
    expect(await within(dialog).findByText(/Orden como root/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await within(dialog).findByText(/podrán leer las conversaciones completas/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await screen.findByRole("heading", { name: "Grupo web creado" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Terminado" })).toHaveTextContent(/Añadir miembro.*con su llave pública/);
    await user.click(screen.getByRole("button", { name: "Ver conversaciones del grupo" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "chats", team: "web" });
  });

  it("crear: un grupo en el que ya estás no se vuelve a crear; las frases tienen que coincidir", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const init = vi.spyOn(bridge, "StartTeamInit");
    await open(user, "Crear grupo");
    await user.type(screen.getByLabelText("Nombre del grupo"), "acme");
    const bar = screen.getByRole("group", { name: "Acciones" });
    expect(bar).toHaveTextContent("Ya estás en el grupo acme: elige otro nombre.");
    expect(screen.queryByLabelText("Administrador del servidor (usuario@equipo)")).toBeNull();
    await user.clear(screen.getByLabelText("Nombre del grupo"));
    await user.type(screen.getByLabelText("Nombre del grupo"), "diseno");
    await user.type(screen.getByLabelText("Frase del grupo"), PHRASE);
    await user.type(screen.getByLabelText("Repite la frase del grupo"), "otra frase distinta 9");
    await user.click(within(bar).getByRole("button", { name: "Crear grupo" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Las dos frases del grupo no coinciden.");
    expect(init).not.toHaveBeenCalled();
  });

  it("unirse: el equipo del servidor sin usuario, el grupo y su frase; el servidor se llama <equipo>-<grupo>", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const join = vi.spyOn(bridge, "StartTeamJoin");
    await open(user, "Unirme a un grupo");
    expect(screen.getByRole("region", { name: /Antes, tu llave/ })).toHaveTextContent(/~\/\.ssh\/id_ed25519\.pub/);
    await user.type(screen.getByLabelText("Nombre del grupo"), "otro");
    await user.type(screen.getByLabelText("Equipo del servidor"), "root@vps.example.com");
    const bar = screen.getByRole("group", { name: "Acciones" });
    expect(bar).toHaveTextContent("Escribe solo el equipo del servidor, sin usuario@.");
    await user.clear(screen.getByLabelText("Equipo del servidor"));
    await user.type(screen.getByLabelText("Equipo del servidor"), "vps.example.com");
    await user.click(within(bar).getByRole("button", { name: "Unirme al grupo" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la frase del grupo.");
    await user.type(screen.getByLabelText("Frase del grupo"), PHRASE);
    await user.click(within(bar).getByRole("button", { name: "Unirme al grupo" }));
    expect(join).toHaveBeenCalledWith({ team: "otro", name: "", host: "vps.example.com", server: "vps-otro" }, PHRASE);
    expectNowhere(PHRASE);
    const dialog = await screen.findByRole("dialog", { name: "Unirme al grupo" });
    expect(await within(dialog).findByText(/El grupo otro todavía no existe en el servidor: lo crea quien lo administra/)).toBeInTheDocument();
  });

  it("unirse a un grupo ya registrado aquí (desde su tarjeta): sin equipo, solo la frase", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const join = vi.spyOn(bridge, "StartTeamJoin");
    await user.click(await screen.findByRole("button", { name: "Unirme al grupo diseno…" }));
    expect(screen.getByLabelText("Nombre del grupo")).toHaveValue("diseno");
    expect(screen.queryByLabelText("Equipo del servidor")).toBeNull();
    await user.type(screen.getByLabelText("Tu nombre en el grupo (opcional)"), "Mael G.");
    await user.type(screen.getByLabelText("Frase del grupo"), PHRASE);
    await user.click(screen.getByRole("button", { name: "Unirme al grupo" }));
    expect(join).toHaveBeenCalledWith({ team: "diseno", name: "Mael G.", host: "", server: "vps-diseno" }, PHRASE);
    const dialog = await screen.findByRole("dialog", { name: "Unirme al grupo" });
    await user.click(await within(dialog).findByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await screen.findByRole("heading", { name: "Ya estás en el grupo diseno" })).toBeInTheDocument();
  });
});
