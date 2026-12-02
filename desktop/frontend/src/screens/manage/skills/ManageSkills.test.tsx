import { screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { sameEmailBridge } from "../../../test/sameEmail";
import { selectOption } from "../../../test/ui";
import { ManageSkills } from "./ManageSkills";

function setup() {
  const onNavigate = vi.fn();
  return { onNavigate, ...renderWithBridge(<ManageSkills onNavigate={onNavigate} />) };
}
const list = async () => within(await screen.findByRole("list", { name: "Skills" }));
const names = async () => (await list()).getAllByRole("checkbox").map((c) => c.getAttribute("aria-label"));
const PERSONAL = "Claude Code (claude · mael@example.com)";

describe("Gestión → Skills", () => {
  it("cada fila dice qué es, si ejecuta código, si lleva secretos y en qué otras cuentas está", async () => {
    setup();
    const row = (await (await list()).findByRole("checkbox", { name: `Marcar «desplegar» de ${PERSONAL}` })).closest("li")!;
    await waitFor(() => expect(row).toHaveTextContent("Distinta en Claude Code (claude-trabajo · mael@empresa.example)"));
    for (const t of ["Skill", "Ejecuta código", "Lleva secretos", "52 KB", "Despliega el proyecto en el VPS"]) expect(row).toHaveTextContent(t);
    expect(screen.getByRole("list", { name: "Notas" })).toHaveTextContent("OpenCode: copysse no puede ver, copiar ni borrar sus skills.");
    expect(screen.getByText(/<b>no es HTML<\/b>/)).toBeInTheDocument();
  });

  it("dos cuentas con el mismo correo se distinguen por su comando en cada fila", async () => {
    renderWithBridge(<ManageSkills onNavigate={() => {}} />, sameEmailBridge());
    const l = await list();
    expect(await l.findByRole("checkbox", { name: "Marcar «desplegar» de Claude Code (claude · mael@example.com)" })).toBeInTheDocument();
    expect(l.getByRole("checkbox", { name: "Marcar «desplegar» de Claude Code (claude-trabajo · mael@example.com)" })).toBeInTheDocument();
    expect(l.getAllByText("claude-trabajo", { selector: "code" }).length).toBeGreaterThan(0);
  });

  it("busca y filtra por tipo, herramienta y favoritas", async () => {
    const { user } = setup();
    await selectOption(user, "Herramienta", "Codex");
    expect(await names()).toHaveLength(2);
    await selectOption(user, "Tipo", "Comando");
    expect(await screen.findByText("Ninguna coincide.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Ver todas" }));
    await user.click(screen.getByRole("button", { name: "Solo favoritas" }));
    expect((await names()).every((n) => n!.includes("revisar-pr"))).toBe(true);
    await user.type(screen.getByLabelText("Buscar"), "nada");
    expect(await screen.findByText("Ninguna coincide.")).toBeInTheDocument();
  });

  it("lo que no se puede borrar dice por qué", async () => {
    setup();
    const row = (await (await list()).findByRole("checkbox", { name: `Marcar «pdf» de ${PERSONAL}` })).closest("li")!;
    expect(row).toHaveTextContent("No se puede copiar, enviar ni borrar: es de un plugin.");
    expect(within(row).getByRole("button", { name: /^Borrar/ })).toBeDisabled();
    expect(within(row).getByRole("button", { name: /^Copiar/ })).toBeDisabled();
  });

  it("Ver: archivos y contenido como texto; nunca HTML", async () => {
    const { user, bridge } = setup();
    const show = vi.spyOn(bridge, "ExtShow");
    await user.click(await screen.findByRole("button", { name: "Ver «notas-agy» de Antigravity (del equipo)" }));
    const dialog = within(await screen.findByRole("dialog", { name: "notas-agy" }));
    expect(await dialog.findByLabelText("Contenido de SKILL.md")).toHaveTextContent("<script>alert(1)</script>");
    expect(document.querySelector("script")).toBeNull();
    expect(show).toHaveBeenCalledTimes(1);
    await user.click(dialog.getByText("Cerrar", { selector: "button" }));
    await user.click(await screen.findByRole("button", { name: `Ver «desplegar» de ${PERSONAL}` }));
    const code = within(await screen.findByRole("dialog", { name: "desplegar" }));
    expect(await code.findByRole("group", { name: "Qué ejecuta" })).toHaveTextContent("scripts/deploy.sh");
    expect(code.getByText("Los posibles secretos salen tapados.")).toBeInTheDocument();
    await user.click(code.getByRole("button", { name: /^logo\.png/ }));
    expect(await code.findByText(/archivo binario/)).toBeInTheDocument();
  });

  it("favorita se marca y se ve", async () => {
    const { user } = setup();
    const row = (await (await list()).findByRole("checkbox", { name: `Marcar «resumen» de ${PERSONAL}` })).closest("li")!;
    await user.click(within(row).getByRole("button", { name: "Favorita «resumen»" }));
    await waitFor(() => expect(within(row).getByRole("button", { name: "Favorita «resumen»" })).toHaveAttribute("aria-pressed", "true"));
  });

  it("Enviar abre Llevar con ella elegida; un MCP, a un archivo", async () => {
    const { user, onNavigate } = setup();
    await user.click(await screen.findByRole("button", { name: `Enviar «resumen» de ${PERSONAL}` }));
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "send", what: "skills", tool: "claude", account: "personal", exts: [expect.stringContaining("resumen")] });
    await user.click(screen.getByRole("button", { name: `Enviar «github» de ${PERSONAL}` }));
    expect(onNavigate).toHaveBeenLastCalledWith(expect.objectContaining({ via: "file" }));
  });

  it("Copiar a otra cuenta: secretos apagados, y lo que ejecuta código se confirma como peligro", async () => {
    const { user, bridge } = setup();
    const copy = vi.spyOn(bridge, "StartExtCopy");
    await user.click(await screen.findByRole("button", { name: `Copiar «desplegar» de ${PERSONAL}` }));
    await selectOption(user, "A qué cuenta", /mael@example.com.*Codex/);
    expect(screen.getByRole("checkbox", { name: "Con los secretos" })).not.toBeChecked();
    await user.click(screen.getByRole("button", { name: "Copiar…" }));
    expect(copy).toHaveBeenCalledWith(expect.objectContaining({ toTool: "codex", toAccount: "principal", replace: false, withSecrets: false }));
    const risk = within(await screen.findByRole("region", { name: "Acción con riesgo" }));
    expect(risk.getByRole("group", { name: "Qué ejecuta" })).toHaveTextContent("scripts/deploy.sh");
    expect(screen.getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
    await user.click(risk.getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(screen.getByRole("button", { name: "Sí, continuar" }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByText(/Listo: 1 instaladas/)).toBeInTheDocument();
  });

  it("varias de dos cuentas: copiar va por cuentas, una cada vez", async () => {
    const { user, bridge } = setup();
    const copy = vi.spyOn(bridge, "StartExtCopy");
    await user.click(await screen.findByRole("checkbox", { name: `Marcar «resumen» de ${PERSONAL}` }));
    await user.click(screen.getByRole("checkbox", { name: /Marcar «migraciones»/ }));
    await user.click(screen.getByRole("button", { name: "Copiar 2 a…" }));
    expect(await screen.findByText(/Se copian por cuentas, una cada vez/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Copiar…" }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    await screen.findByText(/Listo: 1 instaladas/);
    await user.click(screen.getByRole("button", { name: "Cerrar" }));
    expect(await screen.findByRole("dialog", { name: /Copiar «/ })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Copiar…" }));
    await waitFor(() => expect(copy).toHaveBeenCalledTimes(2));
    expect(copy.mock.calls.map(([r]) => r.refs.length)).toEqual([1, 1]);
  });

  it("Borrar va a la papelera; de ahí se restaura o se vacía (peligro)", async () => {
    const { user } = setup();
    await user.click(await screen.findByRole("button", { name: `Borrar «resumen» de ${PERSONAL}` }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    await screen.findByText(/En la papelera: command:resumen/);
    await user.click(screen.getByRole("button", { name: "Cerrar" }));
    await user.click(await screen.findByRole("button", { name: "Papelera (1)" }));
    await user.click(await screen.findByRole("button", { name: "Vaciar papelera…" }));
    expect(await screen.findByRole("region", { name: "Acción con riesgo" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "No" }));
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    await user.click(screen.getByRole("button", { name: "Restaurar «resumen»" }));
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("La papelera está vacía.")).toBeInTheDocument();
  });

  it("una dañada dice qué le pasa y se recupera tal como está; lo ilegible se puede vaciar", async () => {
    const entry = { id: "x-20261101-000000-00000001", tool: "claude", account: "default", scope: "account" as const, kind: "skill" as const, name: "rota", key: "skill:rota",
      description: "", size: 9, path: "/s/rota", deletedAt: "2026-11-01T00:00:00Z", expiresAt: "2026-12-01T00:00:00Z", problem: "no está como se guardó" };
    const mock = createMockBridge({ delayMs: 0 });
    const recover = vi.fn(mock.StartExtTrashRecover);
    const { user } = renderWithBridge(<ManageSkills onNavigate={vi.fn()} />, { ...mock, StartExtTrashRecover: recover, ExtTrash: async () => ({ entries: [entry], size: 9, broken: 1, warnings: [] }) });
    await user.click(await screen.findByRole("button", { name: /^Papelera/ }));
    expect(await screen.findByRole("list", { name: "Papelera de skills" })).toHaveTextContent(/no caduca sola.*no está como se guardó/);
    await user.click(screen.getByRole("button", { name: "Recuperar «rota»" }));
    expect(recover).toHaveBeenCalledWith([entry.id]);
  });

  it("Comparar cuentas: igual, distinta o falta en cada una", async () => {
    const { user, bridge } = setup();
    const matrix = vi.spyOn(bridge, "ExtMatrix");
    await user.click(await screen.findByRole("button", { name: "Comparar cuentas" }));
    const row = await screen.findByRole("row", { name: /^desplegar/ });
    expect(within(row).getAllByRole("cell").map((c) => c.textContent?.trim())).toEqual(["Igual", "Distinta", "Falta", "Falta"]);
    expect(matrix.mock.calls.every(([t]) => t === "")).toBe(true);
  });
});
