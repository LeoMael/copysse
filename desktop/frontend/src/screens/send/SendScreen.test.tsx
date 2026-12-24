import { screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { SendScreen } from "./SendScreen";

const PASS = "frase bien larga y secreta";
const CHAT = "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6";
// Tres pantallas a la vez: con la máquina cargada, más de 1 s.
const SLOW = { timeout: 8_000 };
type User = ReturnType<typeof renderWithBridge>["user"];
type Via = "server" | "file";

const what = (name: string) => screen.findByRole("checkbox", { name }, SLOW);
const bar = () => screen.getByRole("group", { name: "Acciones" });
const results = () => [...screen.getByRole("list", { name: "Resultado de cada cosa" }).children] as HTMLElement[];

/** Conversaciones (una marcada) y la cuenta con su frase. */
async function chooseBoth(user: User, via: Via) {
  await user.click(await screen.findByRole("checkbox", { name: /Migrar el login/ }, SLOW));
  await user.click(await what("Cuenta"));
  const label = via === "server" ? "Frase de entrega" : "Frase de paso";
  for (const field of [await screen.findByLabelText(label), screen.getByLabelText(`Repite la ${label.toLowerCase()}`)]) {
    await user.click(field);
    await user.paste(PASS);
  }
}

async function open(via: Via, bridge = createMockBridge({ delayMs: 0 })) {
  const view = renderWithBridge(<SendScreen via={via} tool="claude" onNavigate={() => {}} />, bridge);
  await chooseBoth(view.user, via);
  return view;
}

/** Sí a todo lo que pregunte el diálogo, con «Entiendo el riesgo» en lo de peligro, hasta que `end` esté a la vista. */
async function acceptAll(user: User, end: () => HTMLElement | null) {
  for (;;) {
    const yes = await waitFor(() => {
      const button = screen.queryByText(/^(Sí|Sí, continuar)$/, { selector: "button" });
      if (!button && !end()) throw new Error("Todavía no pregunta ni termina.");
      return button;
    }, SLOW);
    if (!yes) return;
    const risk = screen.queryByRole("checkbox", { name: "Entiendo el riesgo" });
    if (risk) await user.click(risk);
    await user.click(yes);
  }
}

describe("Llevar varias cosas a la vez", () => {
  it("al servidor: un solo botón, una tras otra y el resultado de cada una; la frase no queda en ningún sitio", async () => {
    const { user, bridge } = await open("server");
    const chats = vi.spyOn(bridge, "StartPush");
    const account = vi.spyOn(bridge, "StartAccountPush");
    expect(await what("Conversaciones")).toHaveAccessibleDescription(/^1 conversación · /);
    expect(screen.getAllByRole("group", { name: "Acciones" })).toHaveLength(1);
    expect(screen.getByText("Para subir a un grupo o algo suelto, lleva una sola cosa.")).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Cuenta, paso 4, hecho" })).toBeInTheDocument();
    await user.click(within(bar()).getByRole("button", { name: "Subir todo a vps" }));
    expect(await screen.findByRole("dialog", { name: "Llevar conversaciones (1 de 2)" })).toBeInTheDocument();
    expect(account).not.toHaveBeenCalled();
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("dialog", { name: "Llevar cuenta (2 de 2)" })).toBeInTheDocument();
    await acceptAll(user, () => screen.queryByRole("heading", { name: "Todo está en vps" }));
    expect(await screen.findByRole("heading", { name: "Todo está en vps" })).toBeInTheDocument();
    expect(chats).toHaveBeenCalledWith({ server: "vps", team: "", space: "personal", tool: "claude", account: "personal", ids: [CHAT], withMemory: false });
    expect(account).toHaveBeenCalledWith(expect.objectContaining({ noPassphrase: false }), PASS);
    expect(results().map((r) => r.textContent)).toEqual([expect.stringMatching(/^Conversaciones · Hecho✓ Subida/), expect.stringMatching(/^Cuenta · Hecho✓ Sesión/)]);
    expect(screen.queryByRole("group", { name: "Qué llevar" })).toBeNull();
    expectNowhere(PASS);
  });

  it("las tres a la vez, numeradas de corrido: conversaciones, skills y cuenta, cada una con su resultado", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen via="server" tool="claude" onNavigate={() => {}} />);
    const skills = vi.spyOn(bridge, "StartExtPush");
    await user.click(await screen.findByRole("checkbox", { name: /Migrar el login/ }, SLOW));
    await user.click(await what("Skills"));
    await user.click((await screen.findAllByRole("checkbox", { name: /revisar-pr/ }))[0]!);
    await user.click(await what("Cuenta"));
    await user.click(await screen.findByRole("checkbox", { name: "Proteger con una frase extra (recomendado)" }));
    expect(screen.getByRole("region", { name: "Cuenta, paso 6, hecho" })).toBeInTheDocument();
    await user.click(within(bar()).getByRole("button", { name: "Subir todo a vps" }));
    expect(await screen.findByRole("dialog", { name: "Llevar conversaciones (1 de 3)" })).toBeInTheDocument();
    await acceptAll(user, () => screen.queryByRole("heading", { name: "Todo está en vps" }));
    expect(await screen.findByRole("heading", { name: "Todo está en vps" })).toBeInTheDocument();
    expect(skills).toHaveBeenCalledTimes(1);
    expect(results().map((r) => r.querySelector("p")!.textContent)).toEqual(["Conversaciones · Hecho", "Skills · Hecho", "Cuenta · Hecho"]);
  });

  it("si una falla, las demás siguen y se dice cuál sí y cuál no; volver a lo que falta deja solo eso marcado", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const { user } = await open("server", { ...base, StartPush: () => Promise.reject({ message: "Sin conexión con vps." }) });
    await user.click(within(bar()).getByRole("button", { name: "Subir todo a vps" }));
    const dialog = await screen.findByRole("dialog", { name: "Llevar conversaciones (1 de 2)" });
    expect(await within(dialog).findByText("Sin conexión con vps.")).toBeInTheDocument();
    expect(dialog).toHaveTextContent("Al cerrar se sigue con lo demás");
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await acceptAll(user, () => screen.queryByRole("region", { name: "Resultado" }));
    expect(await screen.findByRole("heading", { name: "Se llevó 1 de 2" })).toHaveFocus();
    expect(results()[0]).toHaveTextContent(/Conversaciones · No se completó.*Sin conexión con vps\./);
    expect(results()[1]).toHaveTextContent("Cuenta · Hecho");
    await user.click(screen.getByRole("button", { name: "Volver a lo que falta" }));
    expect(await what("Conversaciones")).toBeChecked();
    expect(await what("Cuenta")).not.toBeChecked();
    expect(screen.getByRole("button", { name: "Subir 1 conversación a vps" })).toBeEnabled();
  });

  it("al cancelar una, las que quedan no se empiezan y se dice", async () => {
    const { user, bridge } = await open("server");
    const account = vi.spyOn(bridge, "StartAccountPush");
    await user.click(within(bar()).getByRole("button", { name: "Subir todo a vps" }));
    await user.click(await screen.findByRole("button", { name: "No" }));
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByRole("heading", { name: "No se completó nada" })).toBeInTheDocument();
    expect(results()[0]).toHaveTextContent("Conversaciones · Cancelado");
    expect(results()[1]).toHaveTextContent("Cuenta · Sin empezar");
    expect(account).not.toHaveBeenCalled();
    // Lo elegido y lo escrito siguen ahí para volver a intentarlo.
    await user.click(screen.getByRole("button", { name: "Volver a lo que falta" }));
    expect(screen.getByLabelText("Frase de entrega")).toHaveValue(PASS);
    expect(within(bar()).getByRole("button", { name: "Subir todo a vps" })).toBeEnabled();
  });

  it("a archivos: uno por cosa, cada uno con su ruta", async () => {
    const { user, bridge } = await open("file");
    const exp = vi.spyOn(bridge, "StartExport");
    const auth = vi.spyOn(bridge, "StartAuthExport");
    expect(screen.getByRole("radio", { name: /^Archivo.*Un archivo por cada cosa/ })).toBeChecked();
    await user.click(await within(bar()).findByRole("button", { name: "Crear 2 archivos" }));
    await acceptAll(user, () => screen.queryByRole("heading", { name: "Los archivos están listos" }));
    expect(await screen.findByRole("heading", { name: "Los archivos están listos" })).toBeInTheDocument();
    expect(exp).toHaveBeenCalledWith(expect.objectContaining({ ids: [CHAT] }));
    expect(auth).toHaveBeenCalledWith("claude", "personal", "creds", expect.any(String), PASS);
    expect(screen.getAllByRole("group", { name: "Archivo creado" })).toHaveLength(2);
    expectNowhere(PASS);
  });

  it("dice qué le falta a cada una antes de empezar", async () => {
    const { user } = renderWithBridge(<SendScreen via="server" tool="claude" onNavigate={() => {}} />);
    await user.click(await what("Cuenta"));
    expect(bar()).toHaveTextContent("Conversaciones: marca al menos una conversación.");
    expect(within(bar()).getByRole("button", { name: "Subir todo a vps" })).toBeDisabled();
    await user.click(await screen.findByRole("checkbox", { name: /Migrar el login/ }, SLOW));
    expect(bar()).toHaveTextContent("Cuenta: falta la frase de entrega.");
    await user.click(screen.getByRole("checkbox", { name: "Proteger con una frase extra (recomendado)" }));
    expect(within(bar()).getByRole("button", { name: "Subir todo a vps" })).toBeEnabled();
  });

  it("por SSH solo la cuenta: con más cosas marcadas sale desactivado y dice por qué", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="ssh" tool="claude" onNavigate={() => {}} />);
    expect(await screen.findByRole("radio", { name: /SSH/ })).toBeChecked();
    await user.click(await what("Conversaciones"));
    const ssh = screen.getByRole("radio", { name: /SSH/ });
    expect(ssh).toBeDisabled();
    expect(ssh).toHaveAccessibleName(/Solo lleva la cuenta: desmarca lo demás\./);
    expect(screen.getByRole("radio", { name: /^Mi servidor/ })).toBeChecked();
    await user.click(await what("Cuenta"));
    expect(screen.getByRole("radio", { name: /SSH/ })).toHaveAccessibleName(/De momento, solo para la cuenta\./);
  });

  it("marcar otra cosa no pierde lo elegido ni lo escrito; sin nada marcado no hay a dónde", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="server" tool="claude" onNavigate={() => {}} />);
    await user.click(await screen.findByLabelText("Frase de entrega", {}, SLOW));
    await user.paste(PASS);
    await user.click(await what("Conversaciones"));
    expect(screen.getByLabelText("Frase de entrega")).toHaveValue(PASS);
    await user.click(await what("Conversaciones"));
    expect(screen.getByLabelText("Frase de entrega")).toHaveValue(PASS);
    await user.click(await what("Cuenta"));
    expect(screen.getByRole("region", { name: "Qué, paso 1, en curso" })).toBeInTheDocument();
    expect(screen.queryByRole("radiogroup", { name: "A dónde llevarlo" })).toBeNull();
  });

  it("con Intro en la frase no se adelanta la cuenta: solo el botón de todas", async () => {
    const { user, bridge } = await open("server");
    const account = vi.spyOn(bridge, "StartAccountPush");
    await user.type(screen.getByLabelText("Repite la frase de entrega"), "{Enter}");
    expect(account).not.toHaveBeenCalled();
  });
});
