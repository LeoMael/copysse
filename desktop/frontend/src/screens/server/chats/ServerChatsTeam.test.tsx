import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { ServerScreen } from "../ServerScreen";

const list = () => screen.findByRole("list", { name: "Guardadas allí" });
const OAUTH = "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6";

async function inGroup(user: ReturnType<typeof renderWithBridge>["user"]) {
  await list();
  const where = screen.getByRole("group", { name: "Dónde" });
  expect(within(where).getAllByRole("button").map((b) => b.textContent?.trim())).toEqual(["personal", "Grupo acme"]);
  await user.click(within(where).getByRole("button", { name: "Grupo acme" }));
  return list();
}

describe("Servidor → Conversaciones: en un grupo", () => {
  it("Dónde: un workspace tuyo o un grupo al que ya te uniste; en el grupo, lo de los demás", async () => {
    const { user } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    const rows = within(await inGroup(user)).getAllByRole("listitem");
    expect(rows[0]).toHaveTextContent(/Diseñar la API de pagos.*por ana desde portatil.*Solo en el servidor/);
    expect(screen.getByRole("group", { name: "Acciones" })).toHaveTextContent("2 conversaciones para subir (1 solo está aquí) · 1 conversación para traer");
    expect(screen.getByRole("region", { name: "Grupo acme" })).toBeInTheDocument();
  });

  it("subir: antes, lo que verá el grupo con los posibles secretos (tipo y recuento) y la casilla de la memoria", async () => {
    const { user, bridge } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    const preview = vi.spyOn(bridge, "HubPushPreview");
    const push = vi.spyOn(bridge, "StartPush");
    await user.click(within(await inGroup(user)).getByRole("button", { name: "Subir «Migrar el login a OAuth»" }));
    const share = await screen.findByRole("dialog", { name: "Compartir con el grupo acme" });
    const item = within(await within(share).findByRole("list", { name: "Lo que verá el grupo" })).getByRole("listitem");
    expect(item).toHaveTextContent("3 posibles secretos");
    expect(item).toHaveTextContent("Posibles secretos: 2 asignación *_TOKEN= o *_KEY=, 1 lectura de un .env. Nunca se muestra el valor");
    expect(item).toHaveTextContent("Empieza: «Pasa el login a OAuth; el cliente está en .env con OAUTH_CLIENT_KEY=[posible secreto]»");
    expect(within(share).getByRole("list", { name: "Avisos" })).toHaveTextContent(/Las personas del grupo podrán leer las conversaciones completas/);
    // A1: la vista previa dice lo que se tapa (y no nombra opciones de la terminal); I7: quiénes lo leerán.
    expect(item).toHaveTextContent("Se tapó antes de subirla: 2 registros con tus instrucciones o la memoria, 1 dato de tu cuenta.");
    const notes = within(share).getByRole("list", { name: "Qué se comparte" });
    expect(notes).toHaveTextContent(/Lo leerán: .*quien entre después/);
    expect(notes).toHaveTextContent(/se tapan en los registros/);
    expect(notes).not.toHaveTextContent(/--/);
    expect(preview).toHaveBeenLastCalledWith({ server: "vps-acme", team: "acme", space: "", tool: "claude", account: "personal", ids: [OAUTH], withMemory: false });
    await user.click(within(share).getByRole("checkbox", { name: "Subir también mis instrucciones del agente y la memoria de cada proyecto" }));
    expect(await within(share).findByText(/1 token de GitHub \(ghp_\)/)).toBeInTheDocument();
    expect(within(share).getByText(/el grupo podrá leer tus instrucciones del agente y lo que recuerda/)).toBeInTheDocument();
    await user.click(within(share).getByRole("button", { name: "Compartir 1 conversación" }));
    expect(push).toHaveBeenCalledWith({ server: "vps-acme", team: "acme", space: "", tool: "claude", account: "personal", ids: [OAUTH], withMemory: true });
    const dialog = await screen.findByRole("dialog", { name: "Subir al grupo acme" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText(/Se suben también tus instrucciones del agente/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await within(dialog).findByText(/Subida 7f3c2a10 «Migrar el login a OAuth» al grupo acme/)).toBeInTheDocument();
  });

  it("subir todo al grupo: las que van por primera vez se confirman como peligro (team_new)", async () => {
    const { user, bridge } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    const push = vi.spyOn(bridge, "StartPush");
    await inGroup(user);
    await user.click(screen.getByRole("button", { name: "Subir 2" }));
    const share = await screen.findByRole("dialog", { name: "Compartir con el grupo acme" });
    await user.click(await within(share).findByRole("button", { name: "Compartir 2 conversaciones" }));
    expect(push).toHaveBeenCalledWith(expect.objectContaining({ team: "acme", ids: [], withMemory: false }));
    const dialog = await screen.findByRole("dialog", { name: "Subir al grupo acme" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText(/1 conversación aún no está en el grupo acme/)).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
  });

  it("traer la de otra persona: el comando la sigue como rama tuya y lo dice", async () => {
    const { user, bridge } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    const pull = vi.spyOn(bridge, "StartPull");
    await user.click(within(await inGroup(user)).getByRole("button", { name: "Traer «Diseñar la API de pagos»" }));
    expect(pull).toHaveBeenCalledWith(expect.objectContaining({ server: "vps-acme", team: "acme", cwd: "" }));
    const dialog = await screen.findByRole("dialog", { name: "Traer del grupo acme" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    await user.click(await within(dialog).findByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await screen.findByRole("heading", { name: "Conversaciones listas en este equipo" })).toBeInTheDocument();
    expect(screen.getByText("Algunas son de otras personas del grupo")).toBeInTheDocument();
    const cmds = screen.getByRole("region", { name: "Comandos para retomar" });
    expect(cmds).toHaveTextContent("claude --resume aa11bb22-0000-4000-8000-0000000000a1 --fork-session");
    expect(cmds).toHaveTextContent("Es de ana@portatil: este comando la sigue como rama tuya y la suya no cambia.");
  });

  it("sin tu consentimiento: no se puede subir (lleva a Grupos) pero sí traer", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<ServerScreen tab="chats" team="acme" tool="claude" onNavigate={onNavigate} />,
      createMockBridge({ delayMs: 0, noConsent: true }));
    const rows = within(await list()).getAllByRole("listitem");
    expect(screen.getByText("Falta tu consentimiento para compartir con el grupo acme")).toBeInTheDocument();
    const oauth = rows.find((r) => r.textContent?.includes("Migrar el login"))!;
    expect(within(oauth).getByRole("button", { name: "Subir «Migrar el login a OAuth»" })).toBeDisabled();
    expect(within(rows[0]!).getByRole("button", { name: /^Traer/ })).toBeEnabled();
    expect(screen.getByRole("button", { name: "Subir 2" })).toBeDisabled();
    await user.click(screen.getByRole("button", { name: "Ir a Grupos" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "groups" });
  });

  it("solo con grupos (sin servidor personal): el grupo es el destino, sin elegir", async () => {
    renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noServer: true }));
    const rows = within(await list()).getAllByRole("listitem");
    expect(rows[0]).toHaveTextContent("Diseñar la API de pagos");
    expect(screen.queryByRole("group", { name: "Dónde" })).toBeNull();
    expect(screen.queryByText("Aún no tienes un servidor preparado.")).toBeNull();
  });
});
