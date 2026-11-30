import { act, screen, within } from "@testing-library/react";
import type { ExportReq } from "../../bridge/types";
import { useOperation } from "../../hooks/useOperation";
import { createFakeBridge } from "../../test/fakeBridge";
import { renderWithBridge } from "../../test/render";
import { arrow } from "../../test/ui";
import { OpDialog } from "./OpDialog";

const req: ExportReq = { tool: "claude", account: "", ids: ["a"], project: "", withMemory: false, withCheckpoints: false, out: "/tmp/x", share: false };

function Harness() {
  const op = useOperation();
  return (
    <>
      <button onClick={() => void op.run((b) => b.StartExport(req))}>empezar</button>
      <OpDialog title="Prueba" op={op} />
    </>
  );
}

async function startWithChoice() {
  const fake = createFakeBridge();
  const r = renderWithBridge(<Harness />, fake.bridge);
  await r.user.click(screen.getByRole("button", { name: "empezar" }));
  const dialog = await screen.findByRole("dialog", { name: "Prueba" });
  act(() => fake.emit({ type: "op:choose", payload: { opId: "op-1", chooseId: "ch1",
    question: { kind: "warn", text: "La cuenta ya tiene una sesión iniciada. ¿Qué quieres hacer?" },
    options: [
      { id: "replace", label: "Reemplazar la de claude", detail: "Antes se guarda una copia.", recommended: false },
      { id: "new", label: "Agregar como cuenta nueva", detail: "Se crea claude2.", recommended: true },
      { id: "cancel", label: "Cancelar", detail: "No se cambia nada.", recommended: false },
    ] } }));
  return { ...r, fake, dialog };
}

describe("OpDialog: elección (op:choose)", () => {
  it("tarjetas en un radiogroup con la recomendada preseleccionada, etiquetada y con el foco", async () => {
    const { dialog } = await startWithChoice();
    const group = within(dialog).getByRole("radiogroup", { name: /ya tiene una sesión iniciada/ });
    const radios = within(group).getAllByRole("radio");
    expect(radios).toHaveLength(3);
    const rec = within(group).getByRole("radio", { name: /Agregar como cuenta nueva.*Recomendado.*Se crea claude2/ });
    expect(rec).toBeChecked();
    expect(rec).toHaveFocus();
    expect(within(group).getByRole("radio", { name: /Reemplazar la de claude.*copia/ })).not.toBeChecked();
    expect(within(group).getAllByText("Recomendado")).toHaveLength(1);
    expect(within(dialog).queryByText("Trabajando…")).toBeNull();
  });

  it("con el teclado: las flechas cambian la opción; Enter no elige y Continuar sí", async () => {
    const { user, fake } = await startWithChoice();
    await arrow(user, "ArrowUp");
    expect(screen.getByRole("radio", { name: /Reemplazar/ })).toBeChecked();
    await user.keyboard("{Enter}");
    expect(fake.bridge.Choose).not.toHaveBeenCalled();
    screen.getByRole("button", { name: "Continuar" }).focus();
    await user.keyboard("{Enter}");
    expect(fake.bridge.Choose).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Continuar" }));
    expect(fake.bridge.Choose).toHaveBeenCalledWith("op-1", "ch1", "replace");
    expect(screen.queryByRole("radiogroup")).toBeNull();
    expect(screen.getByText("Trabajando…")).toBeInTheDocument();
  });

  it("Escape no elige: cancela la operación", async () => {
    const { user, fake } = await startWithChoice();
    await user.keyboard("{Escape}");
    expect(fake.bridge.Choose).not.toHaveBeenCalled();
    expect(fake.bridge.Cancel).toHaveBeenCalledWith("op-1");
    expect(screen.getByText("Cancelando…")).toBeInTheDocument();
  });

  it("el botón Cancelar llama a Cancel y muestra el final del backend", async () => {
    const { user, fake } = await startWithChoice();
    await user.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(fake.bridge.Cancel).toHaveBeenCalledWith("op-1");
    expect(fake.bridge.Choose).not.toHaveBeenCalled();
    act(() => fake.emit({ type: "op:error", payload: { opId: "op-1", lines: [{ kind: "warn", text: "Cancelada." }], canceled: true } }));
    expect(screen.getByRole("heading", { name: "Cancelado" })).toBeInTheDocument();
  });

  it("sin opción recomendada no hay nada elegido y Continuar espera", async () => {
    const fake = createFakeBridge();
    const { user } = renderWithBridge(<Harness />, fake.bridge);
    await user.click(screen.getByRole("button", { name: "empezar" }));
    await screen.findByRole("dialog");
    act(() => fake.emit({ type: "op:choose", payload: { opId: "op-1", chooseId: "ch1", question: { kind: "info", text: "¿Cuál?" },
      options: [{ id: "a", label: "A", detail: "", recommended: false }, { id: "b", label: "B", detail: "", recommended: false }] } }));
    expect(screen.getByRole("button", { name: "Continuar" })).toBeDisabled();
    expect(screen.getByRole("radio", { name: "A" })).toHaveFocus();
    await user.click(screen.getByRole("radio", { name: "B" }));
    await user.click(screen.getByRole("button", { name: "Continuar" }));
    expect(fake.bridge.Choose).toHaveBeenCalledWith("op-1", "ch1", "b");
  });

  it("con muchas opciones (3 cuentas + nueva + cancelar): cuerpo desplazable con pie fijo, etiqueta y correo, ids opacos y teclado", async () => {
    const fake = createFakeBridge();
    const { user } = renderWithBridge(<Harness />, fake.bridge);
    await user.click(screen.getByRole("button", { name: "empezar" }));
    const dialog = await screen.findByRole("dialog");
    const acc = (name: string, cmd: string, email: string, recommended = false) =>
      ({ id: `replace:${name}`, label: `Reemplazar ${cmd} (${email})`, detail: "Antes se guarda una copia.", recommended });
    act(() => fake.emit({ type: "op:choose", payload: { opId: "op-1", chooseId: "ch9", question: { kind: "warn", text: "¿Dónde la instalo?" },
      options: [
        acc("personal", "claude", "mael@example.com"),
        acc("trabajo", "claude-trabajo", "mael@empresa.example", true),
        acc("clientes", "claude-clientes", "mael@clientes.example"),
        { id: "new", label: "Agregar como cuenta nueva (claude2)", detail: "Se crea claude2.", recommended: false },
        { id: "cancel", label: "Cancelar", detail: "No se cambia nada.", recommended: false },
      ] } }));
    const group = within(dialog).getByRole("radiogroup", { name: /Dónde la instalo/ });
    // Se desplaza el cuerpo del diálogo, no la lista; «Continuar» queda en el pie fijo, fuera del cuerpo.
    const body = dialog.querySelector("[data-dialog-body]");
    expect(body).toContainElement(group);
    expect(body).not.toContainElement(within(dialog).getByRole("button", { name: "Continuar" }));
    const radios = within(group).getAllByRole("radio");
    expect(radios).toHaveLength(5);
    const rec = within(group).getByRole("radio", { name: /Reemplazar claude-trabajo \(mael@empresa\.example\).*Recomendado/ });
    expect(rec).toBeChecked();
    expect(rec).toHaveFocus();
    await arrow(user, "ArrowDown");
    expect(within(group).getByRole("radio", { name: /claude-clientes \(mael@clientes\.example\)/ })).toBeChecked();
    await arrow(user, "ArrowDown");
    expect(within(group).getByRole("radio", { name: /Agregar como cuenta nueva \(claude2\)/ })).toBeChecked();
    await user.keyboard("{Enter}");
    expect(fake.bridge.Choose).not.toHaveBeenCalled();
    await arrow(user, "ArrowUp", 3);
    expect(within(group).getByRole("radio", { name: /Reemplazar claude \(mael@example\.com\)/ })).toBeChecked();
    await user.click(within(dialog).getByRole("button", { name: "Continuar" }));
    // El id se devuelve tal cual: nunca se interpreta.
    expect(fake.bridge.Choose).toHaveBeenCalledWith("op-1", "ch9", "replace:personal");
  });
});
