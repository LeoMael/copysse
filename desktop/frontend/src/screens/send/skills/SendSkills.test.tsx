import { screen, within } from "@testing-library/react";
import type { ExtPushReq } from "../../../bridge/extTypes";
import { createMockBridge } from "../../../bridge/mock";
import { initialExtItems } from "../../../bridge/mock/extData";
import { extId } from "../../../components/ext/extView";
import { renderWithBridge } from "../../../test/render";
import { expectNowhere } from "../../../test/secrets";
import { selectOption } from "../../../test/ui";
import type { NavTarget } from "../../types";
import { SendScreen } from "../SendScreen";

const idOf = (name: string, account: string) => extId(initialExtItems().find((x) => x.name === name && x.account === account)!);
function setup(target: Partial<NavTarget> = {}) {
  const onNavigate = vi.fn();
  const bridge = createMockBridge({ delayMs: 0 });
  return { onNavigate, ...renderWithBridge(<SendScreen what="skills" {...target} onNavigate={onNavigate} />, bridge) };
}
const PERSONAL = { tool: "claude", account: "personal" };
const refNames = (r: Pick<ExtPushReq, "refs">) => r.refs.map((x) => x.name);

describe("Llevar → Skills", () => {
  it("a mi servidor: lo elegido ya marcado, de una cuenta y sin secretos", async () => {
    const { user, bridge } = setup({ ...PERSONAL, exts: [idOf("resumen", "personal")] });
    const push = vi.spyOn(bridge, "StartExtPush");
    expect(await screen.findByRole("checkbox", { name: "resumen" })).toBeChecked();
    expect(screen.queryByRole("checkbox", { name: "github" })).toBeNull(); // un MCP no va al servidor
    expect(screen.getByRole("checkbox", { name: "Con los secretos" })).not.toBeChecked();
    await user.click(screen.getByRole("button", { name: "Subir 1 skill a vps" }));
    const req = push.mock.calls[0]![0];
    expect(req).toMatchObject({ server: "vps", fav: false, replace: false, withSecrets: false });
    expect(refNames(req)).toEqual(["resumen"]);
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("heading", { name: "Subida a vps terminada" })).toBeInTheDocument();
    expect(screen.getByRole("list", { name: "Resultado" })).toHaveTextContent("Subida command:resumen");
  });

  it("de varias cuentas: se lleva una cada vez y el éxito ofrece seguir", async () => {
    const { user, bridge } = setup({ ...PERSONAL, exts: [idOf("resumen", "personal"), idOf("migraciones", "principal")] });
    const push = vi.spyOn(bridge, "StartExtPush");
    expect(await screen.findByText(/Se lleva lo de una sola cuenta cada vez: 1 skill marcada/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Subir 1 skill a vps" }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    await user.click(await screen.findByRole("button", { name: /^Seguir con las de otra cuenta/ }));
    expect(await screen.findByRole("checkbox", { name: "migraciones" })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Subir 1 skill a vps" }));
    expect(push.mock.calls.map(([r]) => refNames(r))).toEqual([["resumen"], ["migraciones"]]);
  });

  it("un MCP preelegido hacia el servidor dice que va en un archivo", async () => {
    setup({ ...PERSONAL, exts: [idOf("github", "personal")] });
    expect(await screen.findByText(/github: no va al servidor: llévala en un archivo/)).toBeInTheDocument();
  });

  it("con secretos al servidor se confirma como peligro", async () => {
    const { user } = setup({ ...PERSONAL, exts: [idOf("desplegar", "personal")] });
    await user.click(await screen.findByRole("checkbox", { name: "Con los secretos" }));
    await user.click(screen.getByRole("checkbox", { name: "Subir también las que se separaron" }));
    await user.click(screen.getByRole("button", { name: "Subir 1 skill a vps" }));
    expect(await screen.findByRole("group", { name: "Secretos que viajan" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
  });

  it("a un archivo con secretos: pide la frase, la vacía y se confirma como peligro", async () => {
    const { user, bridge } = setup({ ...PERSONAL, via: "file", exts: [idOf("github", "personal")] });
    const exp = vi.spyOn(bridge, "StartExtExport");
    await user.click(await screen.findByRole("checkbox", { name: "Con los secretos" }));
    const create = await screen.findByRole("button", { name: "Crear archivo con 1 skill" });
    await user.click(create);
    expect(exp).not.toHaveBeenCalled();
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la frase de paso.");
    await user.type(screen.getByLabelText("Frase de paso"), "frase de paso larga");
    await user.type(screen.getByLabelText("Repite la frase de paso"), "frase de paso larga");
    await user.click(create);
    expect(exp).toHaveBeenCalledWith(expect.objectContaining({ withSecrets: true, out: expect.stringContaining("extensiones-claude") }), "frase de paso larga");
    expectNowhere("frase de paso larga");
    expect(await screen.findByRole("group", { name: "Secretos que viajan" })).toHaveTextContent("DEPLOY_TOKEN");
  });

  it("sin secretos, el archivo no pide frase", async () => {
    const { user, bridge } = setup({ via: "file", ...PERSONAL });
    const exp = vi.spyOn(bridge, "StartExtExport");
    await user.click(await screen.findByRole("checkbox", { name: "tester" }));
    expect(screen.queryByLabelText("Frase de paso")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Crear archivo con 1 skill" }));
    expect(exp).toHaveBeenCalledWith(expect.objectContaining({ withSecrets: false }), "");
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("group", { name: "Archivo creado" })).toBeInTheDocument();
  });

  it("elegir otra cuenta de origen y copiar a otra cuenta de este equipo", async () => {
    const { user, bridge } = setup(PERSONAL);
    const copy = vi.spyOn(bridge, "StartExtCopy");
    await selectOption(user, "De qué cuenta", "Codex (codex · mael@example.com)");
    await user.click(await screen.findByRole("checkbox", { name: "migraciones" }));
    await user.click(screen.getByRole("button", { name: /Copiar a otra cuenta de este equipo/ }));
    const dialog = within(await screen.findByRole("dialog", { name: /Copiar «migraciones»/ }));
    await user.click(dialog.getByRole("button", { name: "Copiar…" }));
    expect(copy).toHaveBeenCalledWith(expect.objectContaining({ replace: false, withSecrets: false }));
  });
});
