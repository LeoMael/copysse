import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import type { CopysseState, ServerStatus } from "../../../bridge/sessionTypes";
import { renderWithBridge } from "../../../test/render";
import { ServerNav } from "../../../test/serverNav";
import { statusTiles, updateLabel } from "./statusText";

const tile = (name: string | RegExp) => screen.findByRole("group", { name });

async function withStatus(patch: (s: ServerStatus) => ServerStatus) {
  const bridge = createMockBridge({ delayMs: 0 });
  const s = await bridge.ServerStatus("vps");
  return renderWithBridge(<ServerNav start={{ tab: "status" }} />, { ...bridge, ServerStatus: async () => patch(s) });
}

const copysse = (state: CopysseState, needsUpdate: boolean) => (s: ServerStatus): ServerStatus => ({ ...s, copysse: { ...s.copysse, state, needsUpdate } });

describe("Servidor → Estado: qué hay allí", () => {
  it("copysse de allí frente al de aquí, usuario, agentes, tmux, git y espacio; Actualizar lo pone al día", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "status" }} />);
    const update = vi.spyOn(bridge, "StartCopysseUpdate");
    const c = await tile("copysse");
    expect(c).toHaveTextContent("Antiguo");
    expect(c).toHaveTextContent("allí 1.3.0 · aquí 1.4.0");
    expect(await tile("Usuario copysse")).toHaveTextContent("Dedicado a copysse");
    expect(await tile("Claude Code")).toHaveTextContent("2.1.40");
    expect(await tile("Codex")).toHaveTextContent("codex-cli 0.98.0");
    expect(await tile("tmux")).toHaveTextContent("tmux 3.4");
    expect(await tile("git")).toHaveTextContent("git version 2.43.0");
    expect(await tile("Espacio")).toHaveTextContent("19.1 GB libres");
    await user.click(within(c).getByRole("button", { name: "Actualizar copysse en vps" }));
    const dialog = await screen.findByRole("dialog", { name: "Actualizar copysse en el servidor" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(update).toHaveBeenCalledWith("vps");
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(await within(await tile("copysse")).findByText("Al día")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Actualizar copysse en vps" })).toBeNull();
  });

  it.each([["missing", true, "Instalar"], ["unknown", true, "Actualizar"], ["newer", false, ""], ["current", false, ""]] as const)("copysse %s → «%s» %s", async (state, needs, label) => {
    const s = await createMockBridge({ delayMs: 0 }).ServerStatus("vps");
    expect(updateLabel(copysse(state, needs)(s))).toBe(label);
  });

  it("lo que falta y un usuario que puede hacerse root se dicen", async () => {
    const s = await createMockBridge({ delayMs: 0, serverUser: "sudo" }).ServerStatus("vps");
    const tiles = statusTiles({ ...s, codex: "", free: -1 });
    expect(tiles.find((t) => t.name === "Usuario mael")).toMatchObject({ value: "Puede hacerse root", tone: "warn" });
    expect(tiles.find((t) => t.name === "Codex")?.value).toBe("No está");
    expect(tiles.find((t) => t.name === "Espacio")?.value).toBe("No se sabe");
  });

  it("si la revisión no llegó a mirarlo, sin fichas: solo sus avisos", async () => {
    await withStatus((s) => ({ ...s, copysse: { ...s.copysse, state: "" as CopysseState } }));
    expect(await screen.findByRole("region", { name: "Requiere atención" })).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Qué hay en el servidor" })).toBeNull();
  });
});
