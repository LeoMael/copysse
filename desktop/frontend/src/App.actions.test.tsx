// Nada se pierde con el menú de 6: cada acción de la app v0.3.1 (git show v0.3.1:desktop/frontend/src) sigue accesible desde
// el menú nuevo. Cada fila dice dónde estaba, cómo se llega ahora y qué control lo hace.
import { fireEvent, screen, within, type ByRoleMatcher } from "@testing-library/react";
import { App } from "./App";
import { NAV_ITEMS } from "./components/shell/nav";
import { createMockBridge } from "./bridge/mock";
import type { MockOptions } from "./bridge/mock";
import { renderWithBridge } from "./test/render";

type User = ReturnType<typeof renderWithBridge>["user"];
type Step = (user: User) => Promise<unknown>;
type Name = string | RegExp;

const main = () => within(screen.getByRole("main"));
const menu = (name: string): Step => async (u) => u.click(within(screen.getByRole("navigation", { name: "Secciones" })).getByRole("button", { name }));
const tab = (name: string): Step => async (u) => u.click(await main().findByRole("tab", { name }));
const button = (name: Name): Step => async (u) => u.click((await screen.findAllByRole("button", { name }))[0]!);
const radio = (name: Name): Step => async (u) => u.click(await screen.findByRole("radio", { name }));
const checkbox = (name: Name): Step => async (u) => u.click(await screen.findByRole("checkbox", { name }));
const item = (name: string): Step => async (u) => u.click(await screen.findByRole("menuitem", { name }));
const drop = (name: string): Step => async () => fireEvent.drop((await screen.findAllByTestId("dropzone"))[0]!, { dataTransfer: { files: [new File(["x"], name)] } });

const ACCOUNTS = [menu("Gestión"), tab("Cuentas")];
const accountMenu = [...ACCOUNTS, button("Más acciones para claude-trabajo · mael@empresa.example")];
// «Qué» son casillas (se pueden llevar varias cosas); conversaciones llega marcada.
const SEND_ACCOUNT = [menu("Llevar"), checkbox("Cuenta"), checkbox("Conversaciones")];
const SEND_FILE = [...SEND_ACCOUNT, radio(/^Archivo/)];
const KEY = [...SEND_FILE, button("Cambiar (Cómo llevarla)"), radio(/^Llave de acceso/)];
const CHATS_FILE = [menu("Llevar"), radio(/^Archivo/)];
const CHATS_CHOSEN = [...CHATS_FILE, checkbox(/Arreglar tests/)];
const FROM_FILE = [menu("Traer"), tab("De un archivo")];
const PACKAGE = [...FROM_FILE, button("Elegir archivo…")];
const ADVANCED = [...PACKAGE, button("Opciones avanzadas")];
const ACCOUNT_FILE = [...FROM_FILE, drop("cuenta-claude-personal-20261114-1310.copysse-auth")];
const DELIVERY = [menu("Traer"), radio("Cuenta")];
const server = (name: string) => [menu("Servidor"), tab(name)];
const CHATS = server("Conversaciones");
const GROUPS = server("Grupos");
const MEMBERS = [...GROUPS, async (u: User) => u.click((await screen.findAllByRole("button", { name: "Administrar miembros" }))[0]!)];
const SETUP = [...server("Estado"), button("Añadir servidor")];
const CREATE_TEAM = [...GROUPS, button("Crear grupo")];
const JOIN = [...GROUPS, button("Unirme a un grupo")];
const HANDOFF = [menu("Servidor"), button("Pasar un trabajo al servidor")];
const BACK = [menu("Servidor"), button("Traer de vuelta web")];

interface Action {
  /** Dónde estaba en la v0.3.1. */
  was: string;
  steps: Step[];
  /** El control que lo hace ahora. */
  role: ByRoleMatcher;
  name: Name;
  /** Los métodos del puente que lo hacen (cada Start* de la v0.3.1 sale al menos una vez). */
  calls?: string[];
  options?: MockOptions;
}

const a = (was: string, steps: Step[], role: ByRoleMatcher, name: Name, calls: string[] = [], options?: MockOptions): Action => ({ was, steps, role, name, calls, options });

const ACTIONS: Action[] = [
  // Inicio
  a("Inicio → soltar un archivo", [], "button", "Elegir archivo…"),
  a("Inicio → En el servidor → Traer de vuelta", [], "button", "Traer de vuelta web"),
  a("Inicio → En el servidor → Copiar comando para verlo", [], "button", "Copiar comando para verlo"),
  a("Inicio → Ver todo lo que hay allí", [], "button", "Ver sesiones"),
  a("Inicio → Tus cuentas → Ver todas", [], "button", /^Ver cuentas/),
  a("Barra superior → Diagnóstico", [], "button", /^Diagnóstico: /),
  // Llevar mi cuenta
  a("Llevar mi cuenta → Cuenta", SEND_ACCOUNT, "combobox", "Cuenta"),
  a("Llevar mi cuenta → Cómo llevarla", SEND_ACCOUNT, "button", "Cambiar (Cómo llevarla)"),
  a("Llevar mi cuenta → Copiar mi sesión", [...SEND_ACCOUNT, button("Cambiar (Cómo llevarla)")], "radio", /^Copiar mi sesión/),
  a("Llevar mi cuenta → Iniciar sesión en el otro equipo", [...SEND_ACCOUNT, button("Cambiar (Cómo llevarla)")], "radio", /^Iniciar sesión en el otro equipo/),
  a("Llevar mi cuenta → Crear la llave automáticamente", KEY, "button", "Crear la llave automáticamente", ["StartTokenSetup"]),
  a("Llevar mi cuenta → Crear la llave a mano", [...KEY, button("Prefiero hacerlo a mano")], "button", "Guardar llave", ["StartTokenInstall"]),
  a("Llevar mi cuenta → Dónde se guarda", SEND_FILE, "button", /^Cambiar…/),
  a("Llevar mi cuenta → Crear archivo cifrado", SEND_FILE, "button", "Crear archivo cifrado", ["StartAuthExport"]),
  a("Llevar mi cuenta → Por mi servidor → Caduca en", SEND_ACCOUNT, "combobox", "Caduca en"),
  a("Llevar mi cuenta → Por mi servidor → Usar la llave de acceso", SEND_ACCOUNT, "button", "Usar la llave de acceso"),
  a("Llevar mi cuenta → Por mi servidor → Dejarla en mi servidor", SEND_ACCOUNT, "button", "Dejarla en mi servidor", ["StartAccountPush"]),
  a("Llevar mi cuenta → Enviar por SSH", [...SEND_ACCOUNT, radio(/SSH/)], "button", "Enviar por SSH", ["StartAuthSend"]),
  a("Llevar mi cuenta → SSH → Cuenta en el otro equipo", [...SEND_ACCOUNT, radio(/SSH/)], "textbox", "Cuenta en el otro equipo (opcional)"),
  // Traer mi cuenta
  a("Traer mi cuenta → De un archivo → Instalar mi cuenta", ACCOUNT_FILE, "button", "Instalar mi cuenta", ["StartAuthImport"]),
  a("Traer mi cuenta → De un archivo → En qué cuenta se instala", ACCOUNT_FILE, "button", "Cambiar (En qué cuenta se instala)"),
  a("Traer mi cuenta → Desde mi servidor → Qué entrega", DELIVERY, "radio", /^Claude Code · cuenta principal/),
  a("Traer mi cuenta → Desde mi servidor → En qué cuenta se instala", DELIVERY, "button", "Cambiar (En qué cuenta se instala)"),
  a("Traer mi cuenta → Desde mi servidor → Instalar mi cuenta", DELIVERY, "button", "Instalar mi cuenta", ["StartAccountPull"]),
  // Llevar conversaciones
  a("Llevar conversaciones → Cuenta", CHATS_FILE, "combobox", "Cuenta"),
  a("Llevar conversaciones → Proyecto", CHATS_FILE, "combobox", "Proyecto"),
  a("Llevar conversaciones → Buscar", CHATS_FILE, "searchbox", "Buscar"),
  a("Llevar conversaciones → Marcar todas", CHATS_FILE, "checkbox", /^Marcar todas/),
  a("Llevar conversaciones → Es para otra persona", CHATS_CHOSEN, "checkbox", "Es para otra persona"),
  a("Llevar conversaciones → Memoria del proyecto", CHATS_CHOSEN, "checkbox", "Memoria del proyecto"),
  a("Llevar conversaciones → Puntos de restauración", CHATS_CHOSEN, "checkbox", "Puntos de restauración (checkpoints)"),
  a("Llevar conversaciones → Crear archivo", CHATS_CHOSEN, "button", "Crear archivo con 1 conversación", ["StartExport"]),
  // Traer conversaciones e Importar archivo
  a("Importar archivo → Elegir archivo", FROM_FILE, "button", "Elegir archivo…"),
  a("Traer conversaciones → Contenido del archivo", PACKAGE, "region", "Contenido del archivo"),
  a("Traer conversaciones → En otra carpeta", [...PACKAGE, radio(/^En otra carpeta/)], "button", /^Elegir carpeta…/),
  a("Traer conversaciones → Aplicar la memoria", PACKAGE, "checkbox", "Aplicar la memoria del proyecto"),
  a("Traer conversaciones → Aplicar los puntos de restauración", PACKAGE, "checkbox", /^Aplicar los puntos de restauración/),
  a("Traer conversaciones → Traerlas a otra cuenta", ADVANCED, "checkbox", "Traerlas a otra cuenta"),
  a("Traer conversaciones → Reemplazar si ya existe", ADVANCED, "checkbox", "Reemplazar si ya existe"),
  a("Traer conversaciones → No corregir las rutas", ADVANCED, "checkbox", "No corregir las rutas"),
  a("Traer conversaciones → Solo simular", ADVANCED, "checkbox", /^Solo simular/),
  a("Traer conversaciones → Traer", PACKAGE, "button", /^Traer \d+ conversaciones/, ["StartImport"]),
  // Mis cuentas
  a("Mis cuentas → filtro por herramienta", ACCOUNTS, "group", "Filtrar por herramienta"),
  a("Mis cuentas → Lista / Tarjetas", ACCOUNTS, "button", "Tarjetas"),
  a("Mis cuentas → Añadir cuentas", [...ACCOUNTS, button("Añadir cuentas")], "button", /^Añadir (1 cuenta|cuenta)/, ["StartAddAccounts", "StartAddAccount"]),
  a("Mis cuentas → Ponerle un nombre propio", [...ACCOUNTS, button("Añadir cuentas")], "button", "Ponerle un nombre propio"),
  a("Mis cuentas → Usar por defecto", accountMenu, "menuitem", "Usar por defecto", ["StartUseAccount"]),
  a("Mis cuentas → Iniciar sesión", accountMenu, "menuitem", /^Iniciar sesión/, ["StartAccountLogin"]),
  a("Mis cuentas → Comprobar con el servicio", ACCOUNTS, "button", "Comprobar claude-trabajo · mael@empresa.example", ["StartLiveCheck"]),
  a("Mis cuentas → Llevar a otro equipo", accountMenu, "menuitem", "Llevar a otro equipo"),
  a("Mis cuentas → Traer de un archivo", accountMenu, "menuitem", "Traer de un archivo"),
  a("Mis cuentas → Volver a copiar mi sesión", ACCOUNTS, "button", /^Volver a copiar mi sesión en/),
  a("Mis cuentas → ¿Qué hago?", ACCOUNTS, "button", "¿Qué hago?"),
  a("Mis cuentas → Detalles", accountMenu, "menuitem", "Detalles"),
  a("Mis cuentas → Quitar… (con logout)", [...accountMenu, item("Quitar…")], "checkbox", /Cerrar también la sesión/, ["StartRemoveAccount"]),
  a("Mis cuentas → Preparar ahora", [...ACCOUNTS, button("Añadir cuentas")], "button", "Preparar ahora"),
  // Diagnóstico y Preparar este equipo
  a("Diagnóstico → Volver a comprobar", [menu("Este equipo")], "button", "Volver a comprobar"),
  a("Diagnóstico → arreglar un aviso", [menu("Este equipo")], "button", /^Corregir permisos/, ["StartFix"]),
  a("Diagnóstico → instalar el comando de terminal", [menu("Este equipo")], "button", /[Ii]nstalar.*comando/),
  a("Preparar este equipo → Preparar", [menu("Este equipo")], "button", "Preparar", ["StartSetup"]),
  a("Preparar este equipo → Ahora no", [menu("Este equipo")], "button", "Ahora no"),
  // Mi servidor
  a("Mi servidor → sin servidor, Preparar mi servidor", [menu("Servidor")], "button", "Preparar mi servidor", [], { noServer: true, noTeams: true }),
  a("Mi servidor → Preparar (usuario de copysse)", SETUP, "button", "Preparar mi servidor", ["StartServerSetup"]),
  a("Mi servidor → Conectar (un usuario que ya tengo)", [...SETUP, radio(/^Usar un usuario que ya tengo/)], "button", "Conectar mi servidor", ["StartServerUse"]),
  a("Mi servidor → Nombre y llave (avanzadas)", [...SETUP, radio(/^Usar un usuario que ya tengo/), button("Opciones avanzadas")], "textbox", "Tu llave ssh (opcional)"),
  a("Mi servidor → Volver a comprobar", server("Estado"), "button", "Volver a comprobar"),
  a("Mi servidor → Corregir permisos", server("Estado"), "button", /^Corregir permisos/, ["StartServerCheck"]),
  a("Mi servidor → Quitar de este equipo (y borrar lo de allí)", [...server("Estado"), button("Quitar vps de este equipo…")], "checkbox", "Borrar también todo lo que hay en el servidor", ["StartServerRemove"]),
  // En tu servidor y Conversaciones en tu servidor
  a("En tu servidor → Volver a mirar", server("Sesiones"), "button", "Volver a mirar"),
  a("En tu servidor → Trabajando allí", server("Sesiones"), "group", "web en vps"),
  a("En tu servidor → Versiones", CHATS, "button", "Ver versiones de «Refactor del router»"),
  a("En tu servidor → Borrar del servidor…", CHATS, "button", "Borrar del servidor «Refactor del router»", ["StartChatRemove"]),
  a("En tu servidor → Traer", CHATS, "button", "Traer «Refactor del router»", ["StartPull"]),
  a("Conversaciones en tu servidor → Dónde (grupo)", CHATS, "button", "Grupo acme"),
  a("Conversaciones en tu servidor → Cuenta de este equipo", CHATS, "combobox", "Cuenta de este equipo"),
  a("Conversaciones en tu servidor → Subir una", CHATS, "button", "Subir «Migrar el login a OAuth»", ["StartPush"]),
  a("Conversaciones en tu servidor → Solo aquí", [...CHATS, button(/^Solo aquí/)], "button", "Subir «Modo oscuro y variables CSS»"),
  a("Conversaciones en tu servidor → Subir todo", CHATS, "button", "Subir 3"),
  a("Conversaciones en tu servidor → Traer todo", CHATS, "button", "Traer 2"),
  a("Conversaciones en tu servidor → compartir con el grupo (vista previa y memoria)", [...CHATS, button("Grupo acme"), button("Subir «Migrar el login a OAuth»")], "checkbox", /^Subir también mis instrucciones/),
  // Grupo
  a("Grupo → Crear grupo", CREATE_TEAM, "button", "Crear grupo", ["StartTeamInit"]),
  a("Grupo → Unirme", JOIN, "button", "Unirme al grupo", ["StartTeamJoin"]),
  a("Grupo → Mostrar mi llave pública", JOIN, "button", "Mostrar mi llave pública"),
  a("Grupo → Crear mi llave", [...JOIN, button("Mostrar mi llave pública")], "button", "Crear mi llave…", ["StartSSHKeyCreate"], { noSshKey: true }),
  a("Grupo → Unirme a uno ya registrado", GROUPS, "button", "Unirme al grupo diseno…"),
  a("Grupo → Dar mi consentimiento", GROUPS, "button", "Dar mi consentimiento en el grupo acme", [], { noConsent: true }),
  a("Grupo → Ver conversaciones", GROUPS, "button", "Ver las conversaciones del grupo acme"),
  a("Grupo → Salir…", GROUPS, "button", "Salir del grupo acme…", ["StartTeamLeave"]),
  a("Grupo → Añadir miembro", MEMBERS, "button", "Añadir miembro…"),
  a("Grupo → Quitar miembro", MEMBERS, "button", "Quitar miembro…"),
  a("Grupo → Ver sus llaves", MEMBERS, "button", "Ver sus llaves…", ["StartTeamMembers"]),
  // Pasar el trabajo
  a("Pasar el trabajo → Cuenta", HANDOFF, "combobox", /^Cuenta/),
  a("Pasar el trabajo → Elegir otra carpeta", HANDOFF, "button", "Elegir otra carpeta…"),
  a("Pasar el trabajo → Conversación", HANDOFF, "radiogroup", "Conversación"),
  a("Pasar el trabajo → Qué se lleva de tu código", HANDOFF, "radio", /^El árbol entero/),
  a("Pasar el trabajo → Tu cuenta allí", HANDOFF, "radio", /^Llevar mi llave de acceso/),
  a("Pasar el trabajo → Archivos extra", HANDOFF, "button", "Elegir otro archivo…"),
  a("Pasar el trabajo → Subir copysse", HANDOFF, "button", /^Subir copysse/, ["StartInstallCopysse"]),
  a("Pasar el trabajo → Pasar", HANDOFF, "button", "Pasar el trabajo al servidor", ["StartHandoff"]),
  a("Traer de vuelta → Dejar la carpeta de trabajo", BACK, "checkbox", "Dejar la carpeta de trabajo en el servidor"),
  a("Traer de vuelta → Cerrar el agente", BACK, "checkbox", "Cerrar el agente si sigue trabajando"),
  a("Traer de vuelta → Traer", BACK, "button", "Traer de vuelta", ["StartHandoffBack"]),
];

/** Los métodos que cambian algo en la v0.3.1 (BridgeMethods, Start*). */
const STARTS = ["StartExport", "StartImport", "StartAddAccount", "StartRemoveAccount", "StartUseAccount", "StartTokenInstall", "StartAuthExport",
  "StartAuthImport", "StartAuthSend", "StartFix", "StartTokenSetup", "StartAccountLogin", "StartAddAccounts", "StartLiveCheck", "StartSetup",
  "StartServerSetup", "StartServerUse", "StartServerRemove", "StartServerCheck", "StartPush", "StartPull", "StartAccountPush", "StartAccountPull",
  "StartChatRemove", "StartTeamInit", "StartTeamJoin", "StartSSHKeyCreate", "StartTeamLeave", "StartTeamMembers", "StartHandoff", "StartHandoffBack",
  "StartInstallCopysse"];

describe("Menú de 6: las acciones de la v0.3.1 siguen todas", () => {
  it("el menú tiene seis entradas, ni una más, y Ajustes aparte, al final", () => {
    renderWithBridge(<App />);
    const nav = within(screen.getByRole("navigation", { name: "Secciones" }));
    expect(within(nav.getByRole("list")).getAllByRole("button").map((b) => b.textContent)).toEqual(["Inicio", "Gestión", "Llevar", "Traer", "Servidor", "Este equipo"]);
    expect(NAV_ITEMS).toHaveLength(6);
    expect(nav.getAllByRole("button").map((b) => b.textContent).at(-1)).toBe("Ajustes");
  });

  it.each(ACTIONS.map((x) => [x.was, x] as const))("%s", async (_was, { steps, role, name, options }) => {
    const { user } = renderWithBridge(<App />, createMockBridge({ delayMs: 0, ...options }));
    for (const step of steps) await step(user);
    expect((await screen.findAllByRole(role, { name }))[0]).toBeVisible();
  });

  it("cada operación del puente de la v0.3.1 tiene su acción y la sigue llamando alguna pantalla", () => {
    const covered = new Set(ACTIONS.flatMap((x) => x.calls ?? []));
    expect(STARTS.filter((s) => !covered.has(s))).toEqual([]);
    const sources = Object.values(import.meta.glob<string>(["./screens/**/*.{ts,tsx}", "!./**/*.test.*"], { query: "?raw", import: "default", eager: true })).join("\n");
    expect(STARTS.filter((s) => !sources.includes(`.${s}(`))).toEqual([]);
  });
});

