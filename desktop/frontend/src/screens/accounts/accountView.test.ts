import { avatarText, sessionsText, helpFor, menuFlags, primaryOf, type AccountCaps } from "./accountView";

const ALL: AccountCaps = { auth: true, login: true, liveCheck: true };
const CODEX: AccountCaps = { auth: true, login: false, liveCheck: false };
const NONE: AccountCaps = { auth: false, login: false, liveCheck: false };
const base = { loggedIn: true, formatOnly: false, sessionClosed: false, active: false, main: false };

describe("accountView: la acción a la vista según el estado", () => {
  it.each([
    ["sesión copiada que se cerró", { ...base, loggedIn: false, sessionClosed: true }, ALL, "recopy"],
    ["sin sesión y la herramienta sabe iniciarla", { ...base, loggedIn: false }, ALL, "login"],
    ["sin sesión y no sabe (Codex): traerla de un archivo", { ...base, loggedIn: false }, CODEX, "receive"],
    ["sin sesión y sin nada que ofrecer", { ...base, loggedIn: false }, NONE, null],
    ["llave sin comprobar", { ...base, formatOnly: true }, ALL, "check"],
    ["llave sin comprobar, sin comprobación real: usar por defecto", { ...base, formatOnly: true }, CODEX, "use"],
    ["con sesión, no es la de por defecto", base, ALL, "use"],
    ["la de por defecto: llevarla a otro equipo", { ...base, active: true }, ALL, "send"],
    ["la de por defecto sin llevar ni traer", { ...base, active: true }, NONE, null],
  ] as const)("%s", (_, a, caps, want) => {
    expect(primaryOf(a, caps)).toBe(want);
  });

  it("el menú no repite la acción a la vista; la principal no se quita", () => {
    const a = { ...base, active: true, main: true };
    expect(menuFlags(a, ALL, "send")).toEqual({ use: false, login: true, liveCheck: true, send: false, receive: true, remove: false });
    const closed = { ...base, loggedIn: false, sessionClosed: true };
    expect(menuFlags(closed, CODEX, "recopy")).toEqual({ use: true, login: false, liveCheck: false, send: true, receive: false, remove: true });
  });

  it("ayuda solo cuando hay algo que hacer", () => {
    expect(helpFor(base, ALL)).toBeNull();
    expect(helpFor({ ...base, loggedIn: false, sessionClosed: true }, CODEX)).toMatch(/^En el otro equipo: Llevar mi cuenta → Copiar mi sesión/);
    expect(helpFor({ ...base, formatOnly: true }, ALL)).toMatch(/Solo se comprobó la forma/);
    expect(helpFor({ ...base, loggedIn: false }, ALL)).toMatch(/Iniciar sesión/);
    expect(helpFor({ ...base, loggedIn: false }, NONE)).toBeNull();
  });
});

describe("accountView: avatar y conversaciones", () => {
  it("la letra sale del nombre de la cuenta (el correo suele ser el mismo), el número de las numeradas", () => {
    const of = (name: string, email = "mael@example.com", command = "claude") => avatarText({ name, email, command });
    expect(of("personal")).toBe("P");
    expect(of("trabajo")).toBe("T");
    expect(of("3")).toBe("3");
    expect(of("default", "")).toBe("C");
    expect(of("default", "", "agy")).toBe("A");
    expect(of("_raro")).toBe("R");
  });

  it("conversaciones en singular, plural o nada si no se sabe", () => {
    expect(sessionsText(1)).toBe("1 conversación");
    expect(sessionsText(0)).toBe("0 conversaciones");
    expect(sessionsText(-1)).toBe("");
  });
});
