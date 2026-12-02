import { accountLabel, accountParts, accountStatus, defaultCommand, findAccount, toolsWithManyAccounts, emailViaToken, previewAccounts, suggestAccount } from "./accounts";

const acc = (tool: string, name: string, command: string) => ({ tool, name, command });

describe("nombres de cuenta", () => {
  it("propone el siguiente número libre de la herramienta: claude2, claude3…", () => {
    expect(suggestAccount("claude", [acc("claude", "personal", "claude")])).toEqual({ name: "2", command: "claude2" });
    expect(suggestAccount("claude", [acc("claude", "personal", "claude"), acc("claude", "2", "claude2")])).toEqual({ name: "3", command: "claude3" });
    // Un hueco se reutiliza; un comando ya usado por otra cuenta también cuenta como ocupado.
    expect(suggestAccount("claude", [acc("claude", "3", "claude3"), acc("claude", "x", "claude2")])).toEqual({ name: "4", command: "claude4" });
    expect(suggestAccount("codex", [acc("claude", "2", "claude2")])).toEqual({ name: "2", command: "codex2" });
  });

  it("comando por defecto: numeradas sin guion, con nombre propio con guion", () => {
    expect(defaultCommand("claude", "2")).toBe("claude2");
    expect(defaultCommand("codex", "trabajo")).toBe("codex-trabajo");
  });

  it("se nombran por su comando y, al lado, el correo o su nombre: dos con el mismo correo se distinguen", () => {
    expect(accountLabel({ email: "ana@x.es", command: "claude", name: "default" })).toBe("claude · ana@x.es");
    expect(accountLabel({ email: "ana@x.es", command: "claude2", name: "2" })).toBe("claude2 · ana@x.es");
    expect(accountLabel({ email: "", command: "claude2", name: "2" })).toBe("claude2 · cuenta 2");
    expect(accountLabel({ email: "", command: "claude", name: "default" })).toBe("claude · cuenta principal");
    expect(accountParts({ email: "ana@x.es", command: "codex2", name: "2" })).toEqual({ command: "codex2", detail: "ana@x.es" });
  });

  it("una cuenta de otro equipo, sin comando aquí, por su nombre y el equipo", () => {
    expect(accountLabel({ email: "", command: "", name: "2" }, "vps")).toBe("cuenta 2 de vps");
    expect(accountLabel({ email: "", command: "", name: "default" }, "mael@pc")).toBe("cuenta principal de mael@pc");
    expect(accountLabel({ email: "", command: "", name: "2" })).toBe("cuenta 2");
  });

  it("busca la cuenta de este equipo; «default» o vacío es la principal", () => {
    const all = [{ tool: "claude", name: "personal", main: true, command: "claude", email: "a@x.es" }, { tool: "claude", name: "2", main: false, command: "claude2", email: "a@x.es" }];
    expect(findAccount(all, "claude", "2")?.command).toBe("claude2");
    expect(findAccount(all, "claude", "default")?.command).toBe("claude");
    expect(findAccount(all, "claude", "")?.command).toBe("claude");
    expect(findAccount(all, "codex", "2")).toBeUndefined();
    expect([...toolsWithManyAccounts([...all, { tool: "codex" }])]).toEqual(["claude"]);
  });

  it("«vía llave de acceso» solo si el correo no lo dio la sesión en uso", () => {
    expect(emailViaToken({ email: "ana@x.es", emailSource: "stored" })).toBe(true);
    expect(emailViaToken({ email: "ana@x.es", emailSource: "remembered" })).toBe(true);
    expect(emailViaToken({ email: "ana@x.es", emailSource: "status" })).toBe(false);
    expect(emailViaToken({ email: "", emailSource: "stored" })).toBe(false);
  });
});

describe("estado y vista previa de cuentas", () => {
  it("con llave guardada no dice «Sesión iniciada»: no está comprobada", () => {
    expect(accountStatus({ loggedIn: true, formatOnly: true, sessionClosed: false }).label).toBe("Llave guardada (sin comprobar)");
    expect(accountStatus({ loggedIn: true, formatOnly: false, sessionClosed: false }).label).toBe("Sesión iniciada");
    expect(accountStatus({ loggedIn: false, formatOnly: false, sessionClosed: false }).label).toBe("Sin iniciar");
    expect(accountStatus({ loggedIn: false, formatOnly: false, sessionClosed: true })).toEqual({ label: "Sesión cerrada en este equipo", tone: "warn" });
  });

  it("vista previa de N cuentas nuevas: números libres seguidos", () => {
    expect(previewAccounts("claude", [acc("claude", "personal", "claude"), acc("claude", "3", "claude3")], 3).map((p) => p.command))
      .toEqual(["claude2", "claude4", "claude5"]);
  });
});
