import { act, screen, within } from "@testing-library/react";
import type { ExportReq } from "../../bridge/types";
import { useOperation } from "../../hooks/useOperation";
import { createFakeBridge } from "../../test/fakeBridge";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { OpDialog } from "./OpDialog";

const req: ExportReq = { tool: "claude", account: "", ids: ["a"], project: "", withMemory: false, withCheckpoints: false, out: "/tmp/x.copysse", share: false };

function Harness() {
  const op = useOperation();
  return (
    <>
      <button onClick={() => void op.run((b) => b.StartExport(req))}>empezar</button>
      <OpDialog title="Prueba" op={op} />
    </>
  );
}

async function startWithQuestion(danger: boolean) {
  const fake = createFakeBridge();
  const r = renderWithBridge(<Harness />, fake.bridge);
  await r.user.click(screen.getByRole("button", { name: "empezar" }));
  const dialog = await screen.findByRole("dialog", { name: "Prueba" });
  act(() => {
    fake.emit({ type: "op:review", payload: { opId: "op-1", lines: [{ kind: "info", text: "plan del backend" }] } });
    fake.emit({ type: "op:confirm", payload: { opId: "op-1", confirmId: "c1", question: { kind: "danger", text: "¿Reemplazar la sesión abierta?" }, danger } });
  });
  return { ...r, fake, dialog };
}

describe("OpDialog: confirmación de peligro", () => {
  it("un op:error sin canceled es un fallo (rojo)", async () => {
    const { fake } = await startWithQuestion(false);
    act(() => fake.emit({ type: "op:error", payload: { opId: "op-1", lines: [{ kind: "error", text: "falló" }], canceled: false } }));
    expect(screen.getByRole("heading", { name: "No se completó" })).toHaveAttribute("data-outcome", "failed");
  });

  it("es un diálogo modal accesible con el plan y la pregunta", async () => {
    const { dialog } = await startWithQuestion(true);
    expect(dialog).toHaveAttribute("aria-modal", "true");
    expect(within(dialog).getByText("plan del backend")).toBeInTheDocument();
    expect(within(dialog).getByText("¿Reemplazar la sesión abierta?")).toBeInTheDocument();
  });

  it("exige marcar 'Entiendo el riesgo' antes del botón rojo", async () => {
    const { user, fake } = await startWithQuestion(true);
    const yes = screen.getByRole("button", { name: "Sí, continuar" });
    expect(yes).toHaveAttribute("data-variant", "danger");
    expect(yes).toBeDisabled();
    await user.click(screen.getByRole("checkbox", { name: "Entiendo el riesgo" }));
    expect(yes).toBeEnabled();
    await user.click(yes);
    expect(fake.bridge.Answer).toHaveBeenCalledWith("op-1", "c1", true);
  });

  it("Enter y Escape nunca confirman", async () => {
    const { user, fake } = await startWithQuestion(true);
    await user.click(screen.getByRole("checkbox", { name: "Entiendo el riesgo" }));
    screen.getByRole("button", { name: "Sí, continuar" }).focus();
    await user.keyboard("{Enter}");
    expect(fake.bridge.Answer).not.toHaveBeenCalled();
    await user.keyboard("{Escape}");
    expect(fake.bridge.Answer).toHaveBeenCalledTimes(1);
    expect(fake.bridge.Answer).toHaveBeenCalledWith("op-1", "c1", false);
  });

  it("el foco empieza en 'No' y no sale del diálogo", async () => {
    const { user, dialog } = await startWithQuestion(true);
    expect(screen.getByRole("button", { name: "No" })).toHaveFocus();
    for (let i = 0; i < 5; i++) {
      await user.tab();
      expect(dialog).toContainElement(document.activeElement as HTMLElement);
    }
    await user.tab({ shift: true });
    expect(dialog).toContainElement(document.activeElement as HTMLElement);
  });

  it("una pregunta sin peligro no pide la casilla", async () => {
    await startWithQuestion(false);
    expect(screen.queryByRole("checkbox", { name: "Entiendo el riesgo" })).toBeNull();
    expect(screen.getByRole("button", { name: "Sí" })).toBeEnabled();
  });

  it("'No' responde que no", async () => {
    const { user, fake } = await startWithQuestion(true);
    await user.click(screen.getByRole("button", { name: "No" }));
    expect(fake.bridge.Answer).toHaveBeenCalledWith("op-1", "c1", false);
  });

  it("Cancelar mientras trabaja llama a Cancel y muestra el final que mande el backend", async () => {
    const fake = createFakeBridge();
    const { user } = renderWithBridge(<Harness />, fake.bridge);
    await user.click(screen.getByRole("button", { name: "empezar" }));
    await user.click(await screen.findByRole("button", { name: "Cancelar" }));
    expect(fake.bridge.Cancel).toHaveBeenCalledWith("op-1");
    expect(screen.getByText("Cancelando…")).toBeInTheDocument();
    act(() => fake.emit({ type: "op:error", payload: { opId: "op-1", lines: [{ kind: "warn", text: "Cancelada." }], canceled: true } }));
    expect(screen.getByRole("heading", { name: "Cancelado" })).toHaveAttribute("data-outcome", "canceled");
    expect(screen.queryByText("No se completó")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Cerrar" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(fake.listeners()).toBe(0);
  });
});

describe("OpDialog: foco inicial", () => {
  it("mientras trabaja, el foco va al aviso «Trabajando…» (no a Cancelar: un Enter despistado no cancela)", async () => {
    const fake = createFakeBridge();
    const { user } = renderWithBridge(<Harness />, fake.bridge);
    await user.click(screen.getByRole("button", { name: "empezar" }));
    await screen.findByRole("dialog", { name: "Prueba" });
    expect(screen.getByRole("status")).toHaveTextContent("Trabajando…");
    expect(screen.getByRole("status")).toHaveFocus();
    await user.keyboard("{Enter}");
    expect(fake.bridge.Cancel).not.toHaveBeenCalled();
  });

  it("el plan se titula «Lo que va a pasar» y, al terminar, el foco va a «Cerrar»", async () => {
    const { fake } = await startWithQuestion(false);
    expect(screen.getByRole("region", { name: "Lo que va a pasar" })).toHaveTextContent("plan del backend");
    act(() => fake.emit({ type: "op:done", payload: { opId: "op-1", lines: [{ kind: "ok", text: "hecho" }], resume: [] } }));
    expect(screen.getByRole("button", { name: "Cerrar" })).toHaveFocus();
  });
});

describe("OpDialog: enlace y dato pedido (op:open_url, op:input)", () => {
  it("no abre la URL sola: la muestra con «Abrir enlace» (abre al pulsar) y envía el dato secreto vaciando el campo", async () => {
    const fake = createFakeBridge();
    const { user } = renderWithBridge(<Harness />, fake.bridge);
    await user.click(screen.getByRole("button", { name: "empezar" }));
    const dialog = await screen.findByRole("dialog", { name: "Prueba" });
    const url = "https://claude.ai/oauth/authorize?state=1";
    act(() => fake.emit({ type: "op:open_url", payload: { opId: "op-1", url } }));
    expect(fake.bridge.openURL).not.toHaveBeenCalled();
    expect(within(dialog).getByText("Si no se abrió el navegador solo, pulsa Abrir enlace.")).toBeInTheDocument();
    const link = within(dialog).getByRole("group", { name: "Enlace" });
    expect(link).toHaveTextContent(url);
    await user.click(within(link).getByRole("button", { name: "Abrir enlace" }));
    expect(fake.bridge.openURL).toHaveBeenCalledExactlyOnceWith(url);
    act(() => fake.emit({ type: "op:input", payload: { opId: "op-1", inputId: "i7", prompt: { kind: "info", text: "Código" }, secret: true } }));
    expect(within(dialog).queryByText("Trabajando…")).toBeNull();
    const field = within(dialog).getByLabelText("Código") as HTMLInputElement;
    expect(field).toHaveAttribute("type", "password");
    expect(field).toHaveFocus();
    await user.type(field, "secreto-123{Enter}");
    expect(fake.bridge.Input).toHaveBeenCalledWith("op-1", "i7", "secreto-123");
    expect(within(dialog).queryByLabelText("Código")).toBeNull();
    expect(within(dialog).getByText("Trabajando…")).toBeInTheDocument();
    expectNowhere("secreto-123");
  });

  it("un dato no secreto usa un campo de texto; una URL que no es https:// no se ofrece", async () => {
    const fake = createFakeBridge();
    const { user } = renderWithBridge(<Harness />, fake.bridge);
    await user.click(screen.getByRole("button", { name: "empezar" }));
    const dialog = await screen.findByRole("dialog", { name: "Prueba" });
    act(() => {
      fake.emit({ type: "op:open_url", payload: { opId: "op-1", url: "javascript:alert(1)" } });
      fake.emit({ type: "op:input", payload: { opId: "op-1", inputId: "i1", prompt: { kind: "info", text: "Nombre" }, secret: false } });
    });
    expect(within(dialog).queryByRole("button", { name: "Abrir enlace" })).toBeNull();
    expect(fake.bridge.openURL).not.toHaveBeenCalled();
    expect(within(dialog).getByLabelText("Nombre")).toHaveAttribute("type", "text");
  });
});

