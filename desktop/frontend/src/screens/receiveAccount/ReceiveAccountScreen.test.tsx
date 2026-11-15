import { fireEvent, screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { selectOption } from "../../test/ui";
import { ReceiveAccountScreen } from "./ReceiveAccountScreen";

const PASS = "frase de paso larga y secreta";
const FILE_NAME = "claude-personal-token-2026-11-12.copysse-auth";
const FILE = `/home/mael/Descargas/${FILE_NAME}`;
type User = ReturnType<typeof renderWithBridge>["user"];

const drop = (name: string) => fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], name)] } });

async function pickAndType(user: User, pass = PASS) {
  await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
  expect(await screen.findByText(FILE_NAME)).toBeInTheDocument();
  const field = (await screen.findByLabelText("Frase de paso")) as HTMLInputElement;
  expect(field).toHaveAttribute("type", "password");
  expect(field).toHaveFocus();
  await user.type(field, pass);
  return field;
}

describe("Traer mi cuenta: soltar → frase de paso → Instalar", () => {
  it("dos interacciones: por defecto «según el archivo» (\"\"); si ya hay sesión, «Agregar como cuenta nueva» crea claude2", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveAccountScreen tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    const choose = vi.spyOn(bridge, "Choose");
    expect(await screen.findByText(/No necesitas navegador: solo el archivo y su frase de paso\./)).toBeInTheDocument();
    const field = await pickAndType(user);
    expect(screen.queryByRole("combobox", { name: "Cuenta" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Instalar" }));
    expect(imp).toHaveBeenCalledWith(FILE, "", "", PASS);
    expect(field.value).toBe("");
    const dialog = await screen.findByRole("dialog", { name: "Traer mi cuenta" });
    expect(await within(dialog).findByText("Cuenta de destino: personal")).toBeInTheDocument();

    const group = await within(dialog).findByRole("radiogroup", { name: /ya tiene una sesión iniciada/ });
    expect(within(group).getByRole("radio", { name: /Agregar como cuenta nueva.*Recomendado.*claude2/ })).toBeChecked();
    expect(within(group).getAllByRole("radio")).toHaveLength(5);
    expect(within(group).getByRole("radio", { name: /Reemplazar claude \(mael@example\.com\)/ })).not.toBeChecked();
    await user.click(within(dialog).getByRole("button", { name: "Continuar" }));
    expect(choose).toHaveBeenCalledWith("op-1", "ch2", "new");

    expect(await within(dialog).findByText(`¿Borrar ${FILE} ahora?`)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "No" }));
    expect(await screen.findByText("Tu cuenta ya está en este equipo")).toBeInTheDocument();
    expect(screen.getByText("Token instalado en la cuenta nueva 2.")).toBeInTheDocument();
    expect(screen.getByText(`Recuerda borrar ${FILE} del medio donde lo trajiste.`)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Ver estado" })).toBeNull();
    const accounts = await bridge.Accounts("claude");
    expect(accounts.find((a) => a.name === "2")).toMatchObject({ command: "claude2", loggedIn: true });
    expectNowhere(PASS);
  });

  it("eligiendo la cuenta (plegado) y «Reemplazar»: la envía, borra el archivo y Ver estado", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveAccountScreen tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    const choose = vi.spyOn(bridge, "Choose");
    await pickAndType(user);
    await user.click(screen.getByRole("button", { name: "Elegir en qué cuenta se instala" }));
    await selectOption(user, "Cuenta", /mael@empresa\.example/);
    await user.click(screen.getByRole("button", { name: "Instalar" }));
    expect(imp).toHaveBeenCalledWith(FILE, "claude", "trabajo", PASS);
    const dialog = await screen.findByRole("dialog", { name: "Traer mi cuenta" });
    expect(await within(dialog).findByRole("radio", { name: /Reemplazar claude-trabajo.*Recomendado/ })).toBeChecked();
    await user.click(within(dialog).getByRole("button", { name: "Continuar" }));
    expect(choose).toHaveBeenCalledWith("op-1", "ch2", "replace:trabajo");
    await within(dialog).findByText(`¿Borrar ${FILE} ahora?`);
    await user.click(within(dialog).getByRole("button", { name: "Sí" }));
    expect(await screen.findByText("Claude Code ya está iniciado con mael@empresa.example")).toBeInTheDocument();
    expect(screen.getByText(/^Borrado /)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Ver estado" }));
    expect(await within(screen.getByRole("region", { name: "Estado" })).findByText(/Sesión iniciada/)).toBeInTheDocument();
    expectNowhere(PASS);
  });

  it("desde Mis cuentas (con cuenta): ya abre «Elegir en qué cuenta» con esa cuenta", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveAccountScreen tool="claude" account="clientes" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    await pickAndType(user);
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toHaveTextContent("mael@clientes.example");
    await user.click(screen.getByRole("button", { name: "Instalar" }));
    expect(imp).toHaveBeenCalledWith(FILE, "claude", "clientes", PASS);
  });

  it("una frase de paso corta la rechaza el backend y se puede volver a intentar", async () => {
    const { user } = renderWithBridge(<ReceiveAccountScreen tool="claude" onNavigate={() => {}} />);
    await pickAndType(user, "corta");
    await user.click(screen.getByRole("button", { name: "Instalar" }));
    const dialog = await screen.findByRole("dialog", { name: "Traer mi cuenta" });
    expect(await within(dialog).findByText(/al menos 12 caracteres/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(screen.getByLabelText("Frase de paso")).toHaveValue("");
    expect(screen.getByRole("button", { name: "Instalar" })).toBeEnabled();
  });

  it("un archivo de conversaciones: lo dice y lo trae aquí mismo (sin cambiar de pantalla)", async () => {
    const onNavigate = vi.fn();
    renderWithBridge(<ReceiveAccountScreen tool="claude" onNavigate={onNavigate} />);
    drop("conversaciones-api-20261114-1310.copysse");
    expect(await screen.findByRole("status", { name: "Otro tipo de archivo" })).toHaveTextContent("Este archivo contiene conversaciones, no una cuenta.");
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toHaveTextContent(/2 conversaciones/);
    expect(screen.queryByLabelText("Frase de paso")).toBeNull();
    expect(onNavigate).not.toHaveBeenCalled();
  });

  it("un archivo que no es de copysse lo dice en lenguaje llano y no ofrece instalar", async () => {
    renderWithBridge(<ReceiveAccountScreen tool="claude" onNavigate={() => {}} />);
    drop("foto.jpg");
    expect(await screen.findByRole("alert")).toHaveTextContent(/no es de copysse.*Qué hacer/);
    expect(screen.queryByRole("button", { name: "Instalar" })).toBeNull();
  });
});
