import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { HandoffScreen } from "./HandoffScreen";

const WEB_ID = "h-20261126-0830-9f2e";
const MOVIL_ID = "h-20261125-1810-41c7";
const bar = () => screen.getByRole("group", { name: "Acciones" });
const backButton = () => within(bar()).getByRole("button", { name: "Traer de vuelta" });
const NO_CLI = /copysse (handoff|auth)|--[a-z]|git status/;

describe("Traer de vuelta el trabajo del servidor", () => {
  it("con el agente en marcha hay que marcar «Cerrar el agente»; con conflictos, explica dónde están las marcas y cómo seguir", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const { user } = renderWithBridge(<HandoffScreen handoff={WEB_ID} onNavigate={() => {}} />, bridge);
    const back = vi.spyOn(bridge, "StartHandoffBack");
    expect(await screen.findByRole("heading", { level: 1, name: "Traer de vuelta el trabajo" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: /^Lo que va a pasar/ })).toHaveTextContent(/Se traen 5 cambios y la conversación «Refactor del router»/);
    expect(screen.getByRole("group", { name: "Comando para ver el agente" })).toHaveTextContent("tmux -L copysse attach");
    expect(backButton()).toBeDisabled();
    expect(bar()).toHaveTextContent("Marca «Cerrar el agente»");
    await user.click(screen.getByRole("checkbox", { name: "Cerrar el agente si sigue trabajando" }));
    await user.click(screen.getByRole("checkbox", { name: "Dejar mi llave de acceso en la cuenta del servidor" }));
    await user.click(backButton());
    expect(back).toHaveBeenCalledWith({ id: WEB_ID, server: "vps", stop: true, keepRemote: false, keepAuth: true });
    const dialog = await screen.findByRole("dialog", { name: "Traer de vuelta el trabajo" });
    expect(await within(dialog).findByText(/Después se borran del servidor/)).toBeInTheDocument();
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const keep = await within(dialog).findByRole("region", { name: "Acción con riesgo" });
    expect(keep).toHaveTextContent(/dura un año.*hasta que la quites de esa cuenta en el servidor/);
    expect(keep).not.toHaveTextContent(NO_CLI);
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    const done = await screen.findByRole("region", { name: "Traído con conflictos" });
    expect(within(done).getByRole("heading", { name: "El trabajo ya está aquí, con 2 archivos que revisar" })).toHaveFocus();
    expect(done).toHaveTextContent("src/router.ts");
    expect(done).toHaveTextContent("package-lock.json");
    expect(done).toHaveTextContent("en /home/mael/proyectos/web");
    expect(within(done).getByRole("region", { name: "Cómo seguir" })).toHaveTextContent(/busca las marcas <<<<<<<, ======= y >>>>>>>/);
    expect(within(done).getByRole("region", { name: "Cómo seguir" })).toHaveTextContent(`git diff copysse/antes-de-volver/${WEB_ID}/1 copysse/escrito/${WEB_ID}/1`);
    expect(done).toHaveTextContent(`Se quedaron en la rama copysse/vuelta-${WEB_ID} sin escribirse`);
    expect(done).toHaveTextContent("node_modules/.bin/jest");
    expect(done).toHaveTextContent(/había 2 conversaciones más/);
    expect(done).toHaveTextContent(/Tu llave sigue en esa cuenta del servidor/);
    expect(done).not.toHaveTextContent(NO_CLI);
    await user.click(within(done).getByRole("button", { name: /Nada se ha perdido/ }));
    expect(within(done).getByRole("group", { name: "Respaldo de antes de volver" })).toHaveTextContent(`refs/copysse/antes-de-volver/${WEB_ID}/1`);
    expect(within(done).getByRole("group", { name: "Rama con lo del servidor" })).toHaveTextContent(`copysse/vuelta-${WEB_ID}`);
  });

  it("un trabajo que ya terminó vuelve limpio; la memoria nueva se pregunta aparte y «No» trae lo demás; se puede dejar la carpeta en el servidor", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const { user } = renderWithBridge(<HandoffScreen handoff={MOVIL_ID} onNavigate={() => {}} />, bridge);
    const back = vi.spyOn(bridge, "StartHandoffBack");
    expect(await screen.findByRole("region", { name: /^El agente/ })).toHaveTextContent("Ya no está trabajando");
    expect(screen.queryByRole("checkbox", { name: /Dejar mi llave/ })).not.toBeInTheDocument();
    await user.click(screen.getByRole("checkbox", { name: "Dejar la carpeta de trabajo en el servidor" }));
    await user.click(backButton());
    expect(back).toHaveBeenCalledWith({ id: MOVIL_ID, server: "vps", stop: false, keepRemote: true, keepAuth: false });
    const dialog = await screen.findByRole("dialog", { name: "Traer de vuelta el trabajo" });
    expect(await within(dialog).findByText(/^! El servidor se queda como está/)).toBeInTheDocument();
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const memory = await within(dialog).findByRole("group", { name: "Lo nuevo de la memoria" });
    expect(memory).toHaveTextContent("2 líneas nuevas en la memoria y 1 archivo nuevo:");
    expect(memory).toHaveTextContent("notificaciones.md");
    expect(within(dialog).getByRole("region", { name: "Acción con riesgo" })).toHaveTextContent(/podría traer instrucciones/);
    await user.click(within(dialog).getByRole("button", { name: "No" }));
    expect(await screen.findByRole("heading", { name: "El trabajo ya está aquí" })).toBeInTheDocument();
    const done = screen.getByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("Se trajeron 2 archivos de vps a /home/mael/proyectos/movil, sin commit.");
    expect(done).toHaveTextContent("La memoria nueva no se trajo");
    expect(screen.getByRole("region", { name: "Y ahora" })).toHaveTextContent(/El servidor se quedó como estaba: el trabajo sigue en Inicio → Trabajando en tu servidor/);
    expect(screen.getByRole("region", { name: "Y ahora" })).toHaveTextContent(`git diff copysse/antes-de-volver/${MOVIL_ID}/1 copysse/escrito/${MOVIL_ID}/1`);
    expect(done).not.toHaveTextContent(NO_CLI);
    expect((await bridge.HandoffStatus()).find((h) => h.id === MOVIL_ID)?.kept).toBe(true);
  });

  it("si el trabajo ya no está, lo dice y vuelve al inicio", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HandoffScreen handoff="h-20200101-0000-0000" onNavigate={onNavigate} />);
    expect(await screen.findByText("Ese trabajo ya no está en el servidor")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Volver al inicio" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "home" });
  });
});
