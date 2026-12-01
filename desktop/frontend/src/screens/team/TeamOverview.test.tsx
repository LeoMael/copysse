import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { ServerNav } from "../../test/serverNav";

const card = (team: string) => screen.findByRole("region", { name: `Grupo ${team}` });

describe("Grupo: tus grupos, su consentimiento, sus miembros y administrarlos", () => {
  it("cada grupo con su estado, dónde vive, sus miembros y sus conversaciones", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<ServerNav start={{ tab: "groups" }} onNavigate={onNavigate} />);
    const acme = await card("acme");
    expect(acme).toHaveTextContent(/Compartiendo.*copysse-acme@vps\.example\.com.*4 conversaciones/);
    expect(within(within(acme).getByRole("list", { name: "Miembros de acme" })).getAllByRole("listitem").map((li) => li.textContent))
      .toEqual(["mael", "ana", "luis"]);
    const diseno = await card("diseno");
    expect(diseno).toHaveTextContent("Aún no te has unido");
    expect(within(diseno).queryByRole("list", { name: "Miembros de diseno" })).toBeNull();
    await user.click(within(acme).getByRole("button", { name: "Ver las conversaciones del grupo acme" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "chats", team: "acme" });
  });

  it("sin consentimiento: «Dar mi consentimiento» es team join sin frase, con «Entiendo el riesgo»", async () => {
    const bridge = createMockBridge({ delayMs: 0, noConsent: true });
    const { user } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />, bridge);
    const join = vi.spyOn(bridge, "StartTeamJoin");
    const acme = await card("acme");
    expect(acme).toHaveTextContent("Falta tu consentimiento");
    await user.click(within(acme).getByRole("button", { name: "Dar mi consentimiento en el grupo acme" }));
    expect(join).toHaveBeenCalledWith({ team: "acme", name: "", host: "", server: "vps-acme" }, "");
    const dialog = await screen.findByRole("dialog", { name: "Dar mi consentimiento" });
    expect(await within(dialog).findByText(/podrán leer las conversaciones completas/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await within(dialog).findByText(/Estás en el grupo acme/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await within(await card("acme")).findByText("Compartiendo")).toBeInTheDocument();
  });

  it("añadir un miembro: el administrador, el nombre de su llave y su llave pública; después, la orden como root", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const setup = vi.spyOn(bridge, "StartServerSetup");
    const acme = await card("acme");
    await user.click(within(acme).getByRole("button", { name: "Administrar miembros" }));
    await user.click(within(acme).getByRole("button", { name: "Añadir miembro…" }));
    const form = await screen.findByRole("dialog", { name: "Añadir a alguien al grupo acme" });
    await user.click(within(form).getByRole("button", { name: "Añadir su llave…" }));
    expect(within(form).getByRole("alert")).toHaveTextContent("Escribe el administrador como usuario@equipo.");
    await user.type(within(form).getByLabelText("Administrador del servidor (usuario@equipo)"), "root@vps.example.com");
    await user.type(within(form).getByLabelText("Nombre de su llave"), "eva");
    await user.click(within(form).getByRole("button", { name: "Elegir su llave pública…" }));
    expect(await within(form).findByText("ana_ed25519.pub")).toBeInTheDocument();
    await user.click(within(form).getByRole("button", { name: "Añadir su llave…" }));
    expect(setup).toHaveBeenCalledWith({ admin: "root@vps.example.com", name: "", user: "", default: false, team: "acme", member: "eva",
      memberKey: "/home/mael/Descargas/ana_ed25519.pub", removeMember: "" }, "");
    const dialog = await screen.findByRole("dialog", { name: "Añadir un miembro" });
    expect(await within(dialog).findByText(/añadir la llave de eva/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await within(dialog).findByText(/Llave de eva añadida, limitada a la puerta del grupo/)).toBeInTheDocument();
  });

  it("quitar un miembro: avisa de lo que no se deshace y pide la contraseña de sudo en un campo de contraseña", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const setup = vi.spyOn(bridge, "StartServerSetup");
    const acme = await card("acme");
    await user.click(within(acme).getByRole("button", { name: "Administrar miembros" }));
    await user.click(within(acme).getByRole("button", { name: "Quitar miembro…" }));
    const form = await screen.findByRole("dialog", { name: "Quitar a alguien del grupo acme" });
    expect(form).toHaveTextContent(/Lo que ya trajo sigue en su equipo/);
    await user.type(within(form).getByLabelText("Administrador del servidor (usuario@equipo)"), "mael@vps.example.com");
    await user.type(within(form).getByLabelText("Nombre de su llave"), "ana");
    await user.click(within(form).getByRole("button", { name: "Quitar su llave…" }));
    expect(setup).toHaveBeenCalledWith(expect.objectContaining({ team: "acme", member: "", memberKey: "", removeMember: "ana" }), "");
    const dialog = await screen.findByRole("dialog", { name: "Quitar un miembro" });
    await user.click(await within(dialog).findByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    const sudo = await within(dialog).findByLabelText(/Contraseña de sudo/);
    expect(sudo).toHaveAttribute("type", "password");
    await user.type(sudo, "contraseña-de-sudo");
    await user.click(within(dialog).getByRole("button", { name: "Enviar" }));
    expect(await within(dialog).findByText(/ana ya no puede entrar/)).toBeInTheDocument();
  });

  it("ver sus llaves: solo el administrador y sin confirmación; después, al quitar a alguien, se elige de la lista", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const members = vi.spyOn(bridge, "StartTeamMembers");
    const setup = vi.spyOn(bridge, "StartServerSetup");
    const acme = await card("acme");
    await user.click(within(acme).getByRole("button", { name: "Administrar miembros" }));
    await user.click(within(acme).getByRole("button", { name: "Ver sus llaves…" }));
    const form = await screen.findByRole("dialog", { name: "Ver las llaves del grupo acme" });
    expect(within(form).queryByLabelText("Nombre de su llave")).toBeNull();
    await user.click(within(form).getByRole("button", { name: "Ver las llaves…" }));
    expect(within(form).getByRole("alert")).toHaveTextContent("Escribe el administrador como usuario@equipo.");
    await user.type(within(form).getByLabelText("Administrador del servidor (usuario@equipo)"), "root@vps.example.com");
    await user.click(within(form).getByRole("button", { name: "Ver las llaves…" }));
    expect(members).toHaveBeenCalledWith({ admin: "root@vps.example.com", name: "", user: "", default: false, team: "acme", member: "",
      memberKey: "", removeMember: "" });
    const dialog = await screen.findByRole("dialog", { name: "Llaves del grupo" });
    expect(await within(dialog).findByText(/• luis/)).toBeInTheDocument();
    expect(within(dialog).queryByRole("checkbox", { name: "Entiendo el riesgo" })).toBeNull();
    expect(dialog).not.toHaveTextContent(/copysse server/);
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await user.click(within(acme).getByRole("button", { name: "Quitar miembro…" }));
    const rm = await screen.findByRole("dialog", { name: "Quitar a alguien del grupo acme" });
    expect(within(rm).getByLabelText("Administrador del servidor (usuario@equipo)")).toHaveValue("root@vps.example.com");
    expect(within(within(rm).getByRole("list", { name: "Llaves del grupo" })).getAllByRole("listitem").map((li) => li.textContent))
      .toEqual(["mael", "ana", "luis"]);
    await user.click(within(rm).getByRole("button", { name: "Elegir la llave ana" }));
    expect(within(rm).getByLabelText("Nombre de su llave")).toHaveValue("ana");
    await user.click(within(rm).getByRole("button", { name: "Quitar su llave…" }));
    expect(setup).toHaveBeenCalledWith(expect.objectContaining({ admin: "root@vps.example.com", removeMember: "ana", memberKey: "" }), "");
  });

  it("sin grupos: lo dice y ofrece crear uno o unirse", async () => {
    const { user } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />, createMockBridge({ delayMs: 0, noTeams: true }));
    await screen.findByText("Aún no estás en ningún grupo.");
    await user.click(screen.getByRole("button", { name: "Unirme a un grupo" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Unirme a un grupo" })).toBeInTheDocument();
  });
});
