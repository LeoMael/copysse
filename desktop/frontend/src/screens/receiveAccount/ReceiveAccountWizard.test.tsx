import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { ReceiveAccountWizard } from "./ReceiveAccountWizard";

const PASS = "frase de paso larga y secreta";
const FILE_NAME = "claude-personal-token-2026-11-12.copysse-auth";
const FILE = `/home/mael/Descargas/${FILE_NAME}`;

describe("Asistente B: traer mi cuenta", () => {
  it("por defecto «Según el archivo»: envía \"\"; si ya hay sesión, «Agregar como cuenta nueva» crea claude2", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveAccountWizard tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    const choose = vi.spyOn(bridge, "Choose");
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    expect(await screen.findByText(FILE_NAME)).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole("button", { name: /Siguiente/ })).toBeEnabled());
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));

    expect(await screen.findByRole("heading", { name: /Paso 2 de 4.*Frase de paso/ })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: /Según el archivo.*Recomendado/ })).toBeChecked();
    expect(screen.queryByRole("combobox", { name: "Cuenta" })).toBeNull();
    const pass = screen.getByLabelText("Frase de paso") as HTMLInputElement;
    expect(pass).toHaveAttribute("type", "password");
    await user.type(pass, PASS);
    await user.click(screen.getByRole("button", { name: "Instalar en este equipo" }));
    expect(imp).toHaveBeenCalledWith(FILE, "", "", PASS);
    expect(pass.value).toBe("");
    expect(await screen.findByRole("heading", { name: /Paso 3 de 4.*Confirmar/ })).toBeInTheDocument();
    const dialog = await screen.findByRole("dialog", { name: "Traer mi cuenta" });
    expect(await within(dialog).findByText("Cuenta de destino: personal")).toBeInTheDocument();

    // La cuenta de destino ya tiene sesión: elegir, no reemplazar sin preguntar.
    const group = await within(dialog).findByRole("radiogroup", { name: /ya tiene una sesión iniciada/ });
    const add = within(group).getByRole("radio", { name: /Agregar como cuenta nueva.*Recomendado.*claude2/ });
    expect(add).toBeChecked();
    // Todas las cuentas de la herramienta (3) + nueva + cancelar.
    expect(within(group).getAllByRole("radio")).toHaveLength(5);
    expect(within(group).getByRole("radio", { name: /Reemplazar claude \(mael@example\.com\)/ })).not.toBeChecked();
    expect(within(group).getByRole("radio", { name: /Reemplazar claude-clientes \(mael@clientes\.example\)/ })).not.toBeChecked();
    await user.click(within(dialog).getByRole("button", { name: "Continuar" }));
    expect(choose).toHaveBeenCalledWith("op-1", "ch2", "new");

    expect(await within(dialog).findByText(`¿Borrar ${FILE} ahora?`)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "No" }));
    expect(await screen.findByText("Tu cuenta ya está en este equipo")).toBeInTheDocument();
    expect(screen.getByText("Token instalado en la cuenta nueva 2.")).toBeInTheDocument();
    expect(screen.getByText(/Usa claude2 para abrirla/)).toBeInTheDocument();
    expect(screen.getByText(`Recuerda borrar ${FILE} del medio donde lo trajiste.`)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Probar ahora" })).toBeNull();
    const accounts = await bridge.Accounts("claude");
    expect(accounts.find((a) => a.name === "personal")).toMatchObject({ loggedIn: true, email: "mael@example.com" });
    expect(accounts.find((a) => a.name === "2")).toMatchObject({ command: "claude2", loggedIn: true });
    expectNowhere(PASS);
  });

  it("eligiendo la cuenta y «Reemplazar»: la envía, borra el archivo y Probar ahora", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveAccountWizard tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    const choose = vi.spyOn(bridge, "Choose");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    await screen.findByText(FILE_NAME);
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));
    await user.click(await screen.findByRole("radio", { name: /Elegir la cuenta/ }));
    await user.selectOptions(await screen.findByRole("combobox", { name: "Cuenta" }), "trabajo");
    await user.type(screen.getByLabelText("Frase de paso"), PASS);
    await user.click(screen.getByRole("button", { name: "Instalar en este equipo" }));
    expect(imp).toHaveBeenCalledWith(FILE, "claude", "trabajo", PASS);
    const dialog = await screen.findByRole("dialog", { name: "Traer mi cuenta" });
    expect(await within(dialog).findByText("Cuenta de destino: trabajo")).toBeInTheDocument();
    // Se indicó la cuenta: esa es la recomendada.
    expect(await within(dialog).findByRole("radio", { name: /Reemplazar claude-trabajo.*Recomendado/ })).toBeChecked();
    await user.click(within(dialog).getByRole("button", { name: "Continuar" }));
    expect(choose).toHaveBeenCalledWith("op-1", "ch2", "replace:trabajo");
    await within(dialog).findByText(`¿Borrar ${FILE} ahora?`);
    await user.click(within(dialog).getByRole("button", { name: "Sí" }));

    expect(await screen.findByText("Claude Code ya está iniciado con mael@empresa.example")).toBeInTheDocument();
    expect(screen.getByText(/^Borrado /)).toBeInTheDocument();
    expect(screen.getByText(/Copia de respaldo de la anterior/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Probar ahora" }));
    expect(await within(screen.getByRole("region", { name: "Prueba" })).findByText(/Sesión iniciada/)).toBeInTheDocument();
    expectNowhere(PASS);
  });

  it("una frase de paso corta la rechaza el backend y se puede volver a intentar", async () => {
    const { user } = renderWithBridge(<ReceiveAccountWizard tool="claude" onNavigate={() => {}} />);
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    await screen.findByText(FILE_NAME);
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));
    await user.type(await screen.findByLabelText("Frase de paso"), "corta");
    await user.click(screen.getByRole("button", { name: "Instalar en este equipo" }));
    const dialog = await screen.findByRole("dialog", { name: "Traer mi cuenta" });
    expect(await within(dialog).findByText(/al menos 12 caracteres/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await screen.findByRole("heading", { name: /Paso 2 de 4/ })).toBeInTheDocument();
    expect(screen.getByLabelText("Frase de paso")).toHaveValue("");
  });

  it("un archivo de conversaciones redirige a «Traer conversaciones» con el archivo", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<ReceiveAccountWizard tool="claude" onNavigate={onNavigate} />);
    fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], "conversaciones-api-20261114-1310.copysse")] } });
    const card = await screen.findByRole("region", { name: "Otro tipo de archivo" });
    expect(card).toHaveTextContent("Este archivo contiene conversaciones, no una cuenta.");
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
    await user.click(within(card).getByRole("button", { name: "Abrir Traer conversaciones" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "receiveChats", tool: "claude", path: "/home/mael/Descargas/conversaciones-api-20261114-1310.copysse" });
  });

  it("un archivo que no es de copysse lo dice en lenguaje llano", async () => {
    renderWithBridge(<ReceiveAccountWizard tool="claude" onNavigate={() => {}} />);
    fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], "foto.jpg")] } });
    expect(await screen.findByRole("alert")).toHaveTextContent(/no es de copysse.*Qué hacer/);
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
  });
});
