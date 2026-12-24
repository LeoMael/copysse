import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { PAIR_CODE } from "../../../bridge/mock/workspaceCodeOps";
import { renderWithBridge } from "../../../test/render";
import { expectNowhere } from "../../../test/secrets";
import { ServerNav } from "../../../test/serverNav";

const open = () => renderWithBridge(<ServerNav start={{ tab: "spaces" }} />, createMockBridge({ delayMs: 0, manySpaces: true }));

describe("Workspaces: códigos", () => {
  it("dar acceso enseña el código una vez y, al cerrar, no queda en ningún sitio", async () => {
    const { user } = open();
    await user.click(await screen.findByRole("button", { name: "Dar acceso a otro equipo a «personal»" }));
    const dialog = await screen.findByRole("dialog", { name: "Dar acceso a «personal»" });
    expect(await within(dialog).findByRole("group", { name: "Código para el otro equipo" })).toHaveTextContent(PAIR_CODE);
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expectNowhere(PAIR_CODE);
  });

  it("solo se da acceso a los que van con frase y aquí están abiertos", async () => {
    open();
    await screen.findByRole("list", { name: "Workspaces" });
    expect(screen.getAllByRole("button", { name: /^Dar acceso a otro equipo/ })).toHaveLength(1);
  });

  it("abrir con el código del otro equipo", async () => {
    const { user, bridge } = open();
    const start = vi.spyOn(bridge, "StartWorkspaceOpenCode");
    await user.click(await screen.findByRole("button", { name: "Abrir «trabajo» con tu frase" }));
    await user.click(screen.getByRole("button", { name: "Tengo un código de otro equipo" }));
    await user.click(screen.getByRole("button", { name: "Abrir" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Falta el código.");
    await user.type(screen.getByLabelText("Código del otro equipo"), "7k3q 9vxm 2tab");
    await user.click(screen.getByRole("button", { name: "Abrir" }));
    expect(start).toHaveBeenCalledWith("vps", "trabajo", "7k3q 9vxm 2tab");
    expect(await screen.findByText(/abierto en este equipo/)).toBeInTheDocument();
    expectNowhere("7k3q 9vxm 2tab");
  });

  it("crear con código de recuperación: se guarda en el archivo elegido", async () => {
    const { user, bridge } = open();
    const start = vi.spyOn(bridge, "StartWorkspaceNewRecovery");
    await user.click(await screen.findByRole("button", { name: "Crear un workspace" }));
    await user.type(screen.getByLabelText("Nombre"), "casa");
    await user.click(screen.getByRole("radio", { name: /^Con un código de recuperación/ }));
    expect(screen.queryByLabelText("Frase del workspace")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Crear" }));
    expect(await screen.findByText(/Su código de recuperación está en .*copysse-casa-recuperacion\.txt/)).toBeInTheDocument();
    expect(start.mock.calls[0]!.slice(0, 2)).toEqual(["vps", "casa"]);
  });
});
