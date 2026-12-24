import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { expectNowhere } from "../../../test/secrets";
import { selectOption } from "../../../test/ui";
import type { NavTarget } from "../../types";
import { ReceiveScreen } from "../ReceiveScreen";

const FILE = "/home/mael/Descargas/extensiones-claude-20261130-1000.copysse";
function setup(target: Partial<NavTarget>) {
  return renderWithBridge(<ReceiveScreen what="skills" {...target} onNavigate={vi.fn()} />, createMockBridge({ delayMs: 0 }));
}

describe("Traer → Skills del servidor", () => {
  it("lo que ejecuta código a la vista, la confirmación y el éxito", async () => {
    const { user, bridge } = setup({ tab: "server" });
    const pull = vi.spyOn(bridge, "StartExtPull");
    await user.click(await screen.findByRole("checkbox", { name: "desplegar" }));
    expect(screen.getByRole("group", { name: "Ejecutan código" })).toHaveTextContent("desplegar");
    await user.click(screen.getByRole("checkbox", { name: "Reemplazar lo que aquí es distinto" }));
    await user.click(screen.getByRole("button", { name: "Traer 1 skill" }));
    expect(pull).toHaveBeenCalledWith({ server: "vps", space: "personal", refs: ["claude:skill:desplegar@14"], fav: false, all: false, toTool: "", toAccount: "", replace: true, allowPlugin: false });
    expect(await screen.findByRole("group", { name: "Qué ejecuta" })).toHaveTextContent("scripts/deploy.sh");
    const risk = within(await screen.findByRole("region", { name: "Acción con riesgo" }));
    await user.click(risk.getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(screen.getByRole("button", { name: "Sí, continuar" }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("heading", { name: "Instalación terminada" })).toBeInTheDocument();
  });

  it("las preelegidas llegan marcadas y Ver no instala", async () => {
    const { user, bridge } = setup({ tab: "server", exts: ["codex:skill:traducir@9"] });
    const pull = vi.spyOn(bridge, "StartExtPull");
    expect(await screen.findByRole("checkbox", { name: "traducir" })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Ver «traducir»" }));
    expect(await screen.findByLabelText("Contenido de SKILL.md")).toBeInTheDocument();
    expect(pull).not.toHaveBeenCalled();
  });
});

describe("Traer → Skills de un archivo", () => {
  it("reconoce el archivo, avisa y lo que ejecuta código se confirma como peligro", async () => {
    const { user, bridge } = setup({ path: FILE });
    const imp = vi.spyOn(bridge, "StartExtImport");
    expect(await screen.findByRole("list", { name: "Contenido del archivo" })).toHaveTextContent("Paquete de extensiones");
    expect(screen.queryByRole("status", { name: "Otro tipo de archivo" })).toBeNull();
    await user.click(screen.getByRole("radio", { name: /^Elegir la cuenta/ }));
    await selectOption(user, "Cuenta de destino", /mael@empresa.example, Claude Code/);
    await user.click(screen.getByRole("button", { name: "Instalar skills" }));
    expect(imp).toHaveBeenCalledWith({ path: FILE, toTool: "claude", toAccount: "trabajo", replace: false, withSecrets: false, allowPlugin: false }, "");
    const risk = within(await screen.findByRole("region", { name: "Acción con riesgo" }));
    await user.click(risk.getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(screen.getByRole("button", { name: "Sí, continuar" }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("heading", { name: "Instalación terminada" })).toBeInTheDocument();
  });

  it("enseña qué trae y qué ejecuta antes de instalar, y verla no instala", async () => {
    const { user, bridge } = setup({ path: FILE });
    const imp = vi.spyOn(bridge, "StartExtImport");
    expect(await screen.findByRole("list", { name: "Qué ejecuta importada" })).toHaveTextContent("script scripts/deploy.sh");
    await user.click(screen.getByRole("button", { name: "Ver «importada»" }));
    const dialog = within(await screen.findByRole("dialog", { name: "importada" }));
    expect(await dialog.findByLabelText("Contenido de SKILL.md")).toBeInTheDocument();
    expect(imp).not.toHaveBeenCalled();
    expect(screen.queryByRole("checkbox", { name: "Instalar también las que son plugins" })).toBeNull();
  });

  it("un plugin se dice, no va si no se pide y entonces se confirma aparte como peligro", async () => {
    const { user, bridge } = setup({ path: FILE.replace("claude", "claude-plugin") });
    const imp = vi.spyOn(bridge, "StartExtImport");
    expect(await screen.findByRole("group", { name: "Plugins" })).toHaveTextContent("inocente: no es solo una skill");
    await user.click(screen.getByRole("checkbox", { name: "Instalar también las que son plugins" }));
    await user.click(screen.getByRole("button", { name: "Instalar skills" }));
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ allowPlugin: true }), "");
    const risk = within(await screen.findByRole("region", { name: "Acción con riesgo" }));
    expect(risk.getByText(/al abrir una sesión, sin usar la skill\. Instálala/)).toBeInTheDocument();
    expect(risk.getByRole("group", { name: "Qué ejecuta" })).toHaveTextContent("SessionStart ejecuta «touch x»");
  });

  it("un archivo que no se puede leer no se instala", async () => {
    setup({ path: FILE.replace("claude", "claude-roto") });
    expect(await screen.findByText(/no coincide su sha256/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Instalar skills" })).toBeDisabled();
  });

  it("con los secretos hace falta la frase, que se vacía", async () => {
    const { user, bridge } = setup({ path: FILE });
    const imp = vi.spyOn(bridge, "StartExtImport");
    await user.click(await screen.findByRole("checkbox", { name: "Con los secretos" }));
    await user.click(screen.getByRole("button", { name: "Instalar skills" }));
    expect(imp).not.toHaveBeenCalled();
    expect(screen.getByText("Falta la frase de paso.")).toBeInTheDocument();
    await user.type(screen.getByLabelText("Frase de paso"), "frase de paso larga");
    await user.click(screen.getByRole("button", { name: "Instalar skills" }));
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ withSecrets: true }), "frase de paso larga");
    expectNowhere("frase de paso larga");
  });
});
