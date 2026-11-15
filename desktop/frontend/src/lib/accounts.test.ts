import { accountLabel, accountStatus, defaultCommand, emailViaToken, previewAccounts, suggestAccount } from "./accounts";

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

  it("se muestran por el correo y, si no se conoce, por el comando", () => {
    expect(accountLabel({ email: "ana@x.es", command: "claude2", name: "2" })).toBe("ana@x.es");
    expect(accountLabel({ email: "", command: "claude2", name: "2" })).toBe("claude2");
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
