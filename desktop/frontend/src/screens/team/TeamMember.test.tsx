import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { ServerNav } from "../../test/serverNav";

type User = ReturnType<typeof renderWithBridge>["user"];

const card = (team: string) => screen.findByRole("region", { name: `Grupo ${team}` });

async function openJoin(user: User) {
  await card("acme");
  await user.click(screen.getAllByRole("button", { name: "Unirme a un grupo" })[0]!);
  return screen.getByRole("region", { name: /Antes, tu llave/ });
}

describe("Grupo: lo que hace un miembro en este equipo", () => {
  it("unirse: «Mostrar mi llave pública» la enseña entera para copiarla, sin pedirla antes de pulsar", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const read = vi.spyOn(bridge, "SSHKey");
    const keyStep = await openJoin(user);
    expect(read).not.toHaveBeenCalled();
    await user.click(within(keyStep).getByRole("button", { name: "Mostrar mi llave pública" }));
    const box = await within(keyStep).findByRole("group", { name: "Tu llave pública" });
    expect(box).toHaveTextContent(/^ssh-ed25519 AAAA\S+ copysse/);
    expect(within(box).getByRole("button", { name: "Copiar" })).toBeInTheDocument();
    expect(keyStep).toHaveTextContent("/home/mael/.ssh/id_ed25519.pub");
  });

  it("unirse sin llave: ofrece crearla, lo confirma y después la enseña", async () => {
    const bridge = createMockBridge({ delayMs: 0, noSshKey: true });
    const { user } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />, bridge);
    const create = vi.spyOn(bridge, "StartSSHKeyCreate");
    const keyStep = await openJoin(user);
    await user.click(within(keyStep).getByRole("button", { name: "Mostrar mi llave pública" }));
    expect(await within(keyStep).findByText("Este equipo aún no tiene llave ssh.")).toBeInTheDocument();
    await user.click(within(keyStep).getByRole("button", { name: "Crear mi llave…" }));
    expect(create).toHaveBeenCalledWith();
    const dialog = await screen.findByRole("dialog", { name: "Crear mi llave" });
    expect(await within(dialog).findByText(/la llave ssh dedicada ~\/\.ssh\/copysse_ed25519/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Sí" }));
    const box = await within(keyStep).findByRole("group", { name: "Tu llave pública" });
    expect(box).toHaveTextContent(/^ssh-ed25519 \S+ copysse/);
    expect(keyStep).toHaveTextContent("/home/mael/.ssh/copysse_ed25519.pub");
  });

  it("salir de un grupo: dice qué se borra y qué se queda, lo confirma y el grupo desaparece", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "groups" }} />);
    const leave = vi.spyOn(bridge, "StartTeamLeave");
    const remove = vi.spyOn(bridge, "StartServerRemove");
    const acme = await card("acme");
    await user.click(within(acme).getByRole("button", { name: "Salir del grupo acme…" }));
    expect(leave).toHaveBeenCalledWith("vps-acme");
    expect(remove).not.toHaveBeenCalled();
    const dialog = await screen.findByRole("dialog", { name: "Salir del grupo" });
    expect(await within(dialog).findByText(/Saldrás del grupo acme en este equipo/)).toBeInTheDocument();
    expect(dialog).toHaveTextContent(/se quedan en este equipo/);
    expect(dialog).toHaveTextContent(/hasta que quien lo administra la quite/);
    await user.click(within(dialog).getByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText(/Saliste del grupo acme en este equipo/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await card("diseno")).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Grupo acme" })).toBeNull();
  });
});
