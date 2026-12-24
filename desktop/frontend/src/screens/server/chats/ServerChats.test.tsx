import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { ServerScreen } from "../ServerScreen";

const list = () => screen.findByRole("list", { name: "Guardadas allí" });

describe("Servidor → Conversaciones: estado en palabras del usuario, Subir y Traer", () => {
  it("cada conversación guardada con su estado y lo que toca; la barra cuenta lo pendiente de la cuenta", async () => {
    renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    const rows = within(await list()).getAllByRole("listitem");
    const row = (title: string) => rows.find((r) => r.textContent?.includes(title))!;
    const remote = row("Revisar el despliegue en producción");
    expect(remote).toHaveTextContent(/proyecto api.*por mael desde macbook.*Solo en el servidor/);
    expect(within(remote).queryByRole("button", { name: /^Subir/ })).toBeNull();
    expect(row("Refactor del router")).toHaveTextContent("Se separaron: se guardará como copia aparte");
    expect(within(row("Refactor del router")).getByRole("button", { name: "Subir «Refactor del router»" })).toBeInTheDocument();
    expect(within(row("Refactor del router")).getByRole("button", { name: "Traer «Refactor del router»" })).toBeInTheDocument();
    expect(row("Arreglar tests de pagos")).toHaveTextContent("Al día");
    expect(within(row("Arreglar tests de pagos")).queryByRole("button", { name: /^(Subir|Traer)/ })).toBeNull();
    expect(screen.queryByText(/fork|rev\b/i)).toBeNull();
    const bar = screen.getByRole("group", { name: "Acciones" });
    expect(bar).toHaveTextContent("3 conversaciones para subir (1 solo está aquí) · 2 conversaciones para traer");
    expect(within(bar).getByRole("button", { name: "Subir 3" })).toBeInTheDocument();
    expect(within(bar).getByRole("button", { name: "Traer 2" })).toBeInTheDocument();
  });

  it("Traer una nueva: la carpeta sale de la conversación (peligro) y el éxito da el comando para continuar", async () => {
    const { user, bridge } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    const pull = vi.spyOn(bridge, "StartPull");
    await user.click(within(await list()).getByRole("button", { name: "Traer «Revisar el despliegue en producción»" }));
    expect(pull).toHaveBeenCalledWith({ server: "vps", tool: "claude", account: "personal", ids: ["5d6e7f80-0000-4000-8000-00000000aa01"], cwd: "", team: "", space: "personal" });
    const dialog = await screen.findByRole("dialog", { name: "Traer de vps" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText(/La carpeta de destino sale de la conversación/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await screen.findByRole("heading", { name: "Conversaciones listas en este equipo" })).toBeInTheDocument();
    const cmds = screen.getByRole("region", { name: "Comandos para retomar" });
    expect(cmds).toHaveTextContent("cd /home/mael/proyectos/api && claude --resume 5d6e7f80-0000-4000-8000-00000000aa01");
    expect(within(cmds).getByRole("button", { name: /Copiar/ })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Para continuar" })).toHaveTextContent("Pégalo en una terminal y pulsa Intro.");
    await user.click(screen.getByRole("button", { name: "Volver a la lista" }));
    const row = within(await list()).getAllByRole("listitem").find((r) => r.textContent?.includes("Revisar el despliegue"))!;
    expect(row).toHaveTextContent("Al día");
  });

  it("Subir todo lo pendiente con una confirmación; después queda al día", async () => {
    const { user, bridge } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    const push = vi.spyOn(bridge, "StartPush");
    await list();
    await user.click(screen.getByRole("button", { name: "Subir 3" }));
    expect(push).toHaveBeenCalledWith({ server: "vps", tool: "claude", account: "personal", ids: [], withMemory: false, team: "", space: "personal" });
    const dialog = await screen.findByRole("dialog", { name: "Subir a vps" });
    expect(await within(dialog).findByText(/cifradas; el servidor no puede leerlas/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText(/Subida 7f3c2a10 «Migrar el login a OAuth»/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("1 conversación para traer. Antes de nada verás qué se hace.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Subir \d/ })).toBeNull();
  });

  it("lo subido y lo que solo está aquí no se mezclan: «Guardadas allí» por omisión y «Solo aquí», con cuántas hay", async () => {
    const { user } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />);
    expect(await list()).not.toHaveTextContent("Modo oscuro");
    const tabs = screen.getByRole("group", { name: "Qué conversaciones" });
    expect(within(tabs).getByRole("button", { name: "Guardadas allí (6)" })).toHaveAttribute("aria-pressed", "true");
    await user.click(within(tabs).getByRole("button", { name: "Solo aquí (1)" }));
    const local = within(screen.getByRole("list", { name: "Solo aquí" })).getAllByRole("listitem");
    expect(local).toHaveLength(1);
    expect(local[0]).toHaveTextContent(/Modo oscuro y variables CSS.*Solo aquí/);
    expect(screen.queryByRole("list", { name: "Guardadas allí" })).toBeNull();
  });

  it("sin nada guardado allí lo dice y lleva a lo que solo está aquí; con todo subido, al revés", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const all = (await bridge.HubList({ server: "vps", tool: "claude", account: "personal", ids: [], cwd: "", team: "", space: "personal" }));
    const only = all.chats.filter((c) => c.status === "local_only");
    const content = await bridge.ServerShow("vps");
    const none = { ...content, spaces: content.spaces.map((sp) => ({ ...sp, chats: [] })) };
    const { user, unmount } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />, { ...bridge, HubList: async () => ({ ...all, chats: only }), ServerShow: async () => none });
    expect(await screen.findByText("Aún no hay nada guardado allí.")).toBeInTheDocument();
    await user.click(await screen.findByRole("button", { name: "Ver las que solo están aquí" }));
    expect(screen.getByRole("list", { name: "Solo aquí" })).toHaveTextContent("Modo oscuro");
    unmount();
    const other = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />, { ...bridge, HubList: async () => ({ ...all, chats: all.chats.filter((c) => c.status !== "local_only") }) });
    await list();
    await other.user.click(screen.getByRole("button", { name: "Solo aquí (0)" }));
    await other.user.click(screen.getByRole("button", { name: "Ver lo guardado allí" }));
    expect(await list()).toBeInTheDocument();
  });

  it("una subida que falla se ve, también al cerrar su diálogo, hasta que se vuelve a intentar; cancelar no es un fallo", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const push = vi.fn().mockRejectedValueOnce({ message: "no queda sitio en el disco del servidor" });
    const { user } = renderWithBridge(<ServerScreen tab="chats" tool="claude" onNavigate={() => {}} />, { ...bridge, StartPush: (req) => push(req) ?? bridge.StartPush(req) });
    await list();
    await user.click(screen.getByRole("button", { name: "Subir 3" }));
    const dialog = await screen.findByRole("dialog", { name: "Subir a vps" });
    expect(await within(dialog).findByText("no queda sitio en el disco del servidor")).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    const note = screen.getByRole("alert");
    expect(note).toHaveTextContent("La última subida falló");
    expect(note).toHaveTextContent("lo que no se subió sigue en este equipo."); // R3: no todas salen en «Solo aquí»
    expect(note).toHaveTextContent("no queda sitio en el disco del servidor");
    await user.click(screen.getByRole("button", { name: "Subir 3" }));
    const again = await screen.findByRole("dialog", { name: "Subir a vps" });
    await user.click(await within(again).findByRole("button", { name: "No" }));
    await user.click(await within(again).findByRole("button", { name: "Cerrar" }));
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("Antigravity ya puede llevar conversaciones al servidor, marcado como experimental (y traerlas es de peligro)", async () => {
    const { user } = renderWithBridge(<ServerScreen tab="chats" tool="agy" account="2" onNavigate={() => {}} />);
    expect(await screen.findByText("Antigravity es experimental en el servidor")).toBeInTheDocument();
    expect(screen.getByText(/solo se reanudan con la misma cuenta/)).toBeInTheDocument();
    expect(screen.getByRole("combobox", { name: "Cuenta de este equipo" })).toHaveTextContent("agy2");
    await user.click(within(await list()).getByRole("button", { name: "Traer «Prototipo de agente en el portátil»" }));
    const dialog = await screen.findByRole("dialog", { name: "Traer de vps" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText(/Antigravity CLI es EXPERIMENTAL/)).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
  });

  it("sin servidor lo dice y lleva a conectarlo", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<ServerScreen tab="chats" onNavigate={onNavigate} />, createMockBridge({ delayMs: 0, noServer: true, noTeams: true }));
    expect(await screen.findByText("Aún no has conectado ningún servidor.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Conectar un servidor" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", flow: "connect" });
  });
});
