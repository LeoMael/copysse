import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { DoctorScreen } from "./DoctorScreen";

describe("Diagnóstico", () => {
  it("avisos arriba con explicación, OK plegados y sin etiquetas de nivel visibles", async () => {
    renderWithBridge(<DoctorScreen tool="" onNavigate={() => {}} />);
    expect(await screen.findByText("3 avisos que revisar.")).toBeInTheDocument();
    const attention = screen.getByRole("region", { name: "Requiere atención" });
    expect(within(attention).getByText(/Otros usuarios pueden leer la carpeta/)).toBeInTheDocument();
    expect(within(attention).getByText(/Se arregla dejando la carpeta solo para ti/)).toBeInTheDocument();
    // Los nombres de las herramientas llegan con Tools(), que puede resolver después de DoctorChecks().
    expect(await within(attention).findByText("Claude Code · cuenta trabajo")).toBeInTheDocument();
    expect(within(attention).getAllByRole("img", { name: /Aviso|Error/ }).length).toBe(3);
    const optional = screen.getByRole("region", { name: "Opcional" });
    expect(within(optional).getByText(/Si quieres usar copysse desde la terminal/)).toBeInTheDocument();
    const ok = screen.getByRole("region", { name: "Comprobaciones correctas" });
    expect(within(ok).getByRole("button", { name: /Claude Code · 3 comprobaciones correctas/ })).toHaveAttribute("aria-expanded", "false");
    const text = document.body.textContent ?? "";
    for (const word of ["Correcto:", "Aviso:", "Error:", "Información:"]) expect(text).not.toContain(word);
  });

  it("el resumen dice cuántos avisos se arreglan con un clic; con todo bien, cuántas comprobaciones fueron bien", async () => {
    const { unmount } = renderWithBridge(<DoctorScreen tool="" onNavigate={() => {}} />);
    expect(await screen.findByText("1 se arregla con un clic; los demás dicen qué significan y si te afectan.")).toBeInTheDocument();
    unmount();
    const base = createMockBridge({ delayMs: 0 });
    renderWithBridge(<DoctorScreen tool="" onNavigate={() => {}} />,
      { ...base, DoctorChecks: async () => (await base.DoctorChecks()).filter((c) => c.level === "ok") });
    expect(await screen.findByText("Todo bien.")).toBeInTheDocument();
    expect(screen.getByText("7 comprobaciones correctas: copysse funciona bien en este equipo.")).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Requiere atención" })).toBeNull();
  });

  it("si no se puede comprobar, lo dice en lenguaje llano con qué hacer", async () => {
    const base = createMockBridge({ delayMs: 0 });
    renderWithBridge(<DoctorScreen tool="" onNavigate={() => {}} />, { ...base, DoctorChecks: () => Promise.reject("No se pudo leer la configuración.") });
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("No se pudo leer la configuración.");
    expect(alert).toHaveTextContent("Qué hacer: pulsa «Volver a comprobar»");
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("Arreglar: confirma, arregla y vuelve a comprobar", async () => {
    const { user, bridge } = renderWithBridge(<DoctorScreen tool="" onNavigate={() => {}} />);
    const fix = vi.spyOn(bridge, "StartFix");
    const button = await screen.findByRole("button", { name: /Corregir permisos: Otros usuarios pueden leer/ });
    expect(button).toHaveTextContent("Corregir permisos");
    await user.click(button);
    expect(fix).toHaveBeenCalledWith("perm:claude:trabajo");
    const dialog = await screen.findByRole("dialog", { name: "Arreglar" });
    expect(await within(dialog).findByText(/permisos 700/)).toBeInTheDocument();
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText("Permisos arreglados.")).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("2 avisos que revisar.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Corregir permisos: Otros usuarios/ })).toBeNull();
  });

  it("instalar el comando de terminal muestra todas las líneas del resultado (p. ej., lo del PATH)", async () => {
    const { user } = renderWithBridge(<DoctorScreen tool="" onNavigate={() => {}} />);
    await user.click(await screen.findByRole("button", { name: /^Instalar comando de terminal: El comando de terminal/ }));
    const dialog = await screen.findByRole("dialog", { name: "Arreglar" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText(/Comando de terminal instalado/)).toBeInTheDocument();
    expect(within(dialog).getByText(/añade \/home\/mael\/.local\/bin a tu PATH/)).toBeInTheDocument();
  });
});
