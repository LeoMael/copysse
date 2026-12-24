import type { ConnectMethods } from "./connectTypes";
import type { WorkspaceMethods } from "./workspaceTypes";
import type { ManageMethods } from "./manageApi";
import { createWailsBridge } from "./wails";
import { isMockMode } from "./index";

describe("puente Wails", () => {
  afterEach(() => {
    delete window.go;
    delete window.runtime;
  });

  it("llama a window.go.desktop.API con los mismos nombres y argumentos", async () => {
    const Sessions = vi.fn(async () => ({ items: [], warnings: [] }));
    window.go = { desktop: { API: { Sessions } } };
    const b = createWailsBridge();
    await expect(b.Sessions("claude", "trabajo", "/p", false)).resolves.toEqual({ items: [], warnings: [] });
    expect(Sessions).toHaveBeenCalledWith("claude", "trabajo", "/p", false);
  });

  it("expone InspectBundle y DefaultAuthExportPath", async () => {
    const InspectBundle = vi.fn(async () => ({ tool: "claude" }));
    const DefaultAuthExportPath = vi.fn(async () => "/x.copysse-auth");
    window.go = { desktop: { API: { InspectBundle, DefaultAuthExportPath } } };
    const b = createWailsBridge();
    await b.InspectBundle("/p.copysse");
    await b.DefaultAuthExportPath("claude", "", "creds");
    expect(InspectBundle).toHaveBeenCalledWith("/p.copysse");
    expect(DefaultAuthExportPath).toHaveBeenCalledWith("claude", "", "creds");
  });

  it("expone los métodos del rediseño (DoctorChecks, StartFix, TokenSetupInfo, StartAuthSend)", async () => {
    const api = {
      DoctorChecks: vi.fn(async () => []), StartFix: vi.fn(async () => "op"),
      TokenSetupInfo: vi.fn(async () => ({ command: "", intro: [], hasToken: false })), StartAuthSend: vi.fn(async () => "op"),
    };
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    await b.DoctorChecks();
    await b.StartFix("perm:x");
    await b.TokenSetupInfo("claude", "");
    await b.StartAuthSend("claude", "trabajo", "ana@pc", "", "token");
    expect(api.StartFix).toHaveBeenCalledWith("perm:x");
    expect(api.TokenSetupInfo).toHaveBeenCalledWith("claude", "");
    expect(api.StartAuthSend).toHaveBeenCalledWith("claude", "trabajo", "ana@pc", "", "token");
  });

  it("expone DetectFile y Choose", async () => {
    const api = { DetectFile: vi.fn(async () => ({ kind: "account", detail: [] })), Choose: vi.fn(async () => {}) };
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    await expect(b.DetectFile("/x.bin")).resolves.toEqual({ kind: "account", detail: [] });
    await b.Choose("op-1", "ch1", "new");
    expect(api.DetectFile).toHaveBeenCalledWith("/x.bin");
    expect(api.Choose).toHaveBeenCalledWith("op-1", "ch1", "new");
  });

  it("expone iniciar sesión, varias cuentas, la comprobación real y preparar el equipo", async () => {
    const api = {
      StartAccountLogin: vi.fn(async () => "op-1"), StartAddAccounts: vi.fn(async () => "op-2"), StartLiveCheck: vi.fn(async () => "op-3"),
      SetupPlan: vi.fn(async () => []), StartSetup: vi.fn(async () => "op-4"), FirstRun: vi.fn(async () => true),
    };
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    await b.StartAccountLogin("claude", "2");
    await b.StartAddAccounts("claude", 3);
    await b.StartLiveCheck("claude", "trabajo");
    await b.SetupPlan();
    await b.StartSetup(["shell-functions"]);
    await expect(b.FirstRun()).resolves.toBe(true);
    expect(api.StartAccountLogin).toHaveBeenCalledWith("claude", "2");
    expect(api.StartAddAccounts).toHaveBeenCalledWith("claude", 3);
    expect(api.StartLiveCheck).toHaveBeenCalledWith("claude", "trabajo");
    expect(api.StartSetup).toHaveBeenCalledWith(["shell-functions"]);
  });

  it("expone StartTokenSetup e Input", async () => {
    const api = { StartTokenSetup: vi.fn(async () => "op-7"), Input: vi.fn(async () => {}) };
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    await expect(b.StartTokenSetup("claude", "trabajo")).resolves.toBe("op-7");
    await b.Input("op-7", "in1", "codigo");
    expect(api.StartTokenSetup).toHaveBeenCalledWith("claude", "trabajo");
    expect(api.Input).toHaveBeenCalledWith("op-7", "in1", "codigo");
  });

  it("expone lo que hay en el servidor, sus versiones y borrarlo de allí", async () => {
    const api = { ServerShow: vi.fn(async () => ({ server: "vps" })), ServerChatVersions: vi.fn(async () => ({ versions: [] })), StartChatRemove: vi.fn(async () => "op-1") };
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    const ref = { server: "vps", team: "", space: "personal", tool: "claude", id: "a" };
    await b.ServerShow("vps");
    await b.ServerChatVersions(ref);
    await expect(b.StartChatRemove({ server: "vps", team: "", space: "personal", ids: ["claude:a"] })).resolves.toBe("op-1");
    expect(api.ServerShow).toHaveBeenCalledWith("vps");
    expect(api.ServerChatVersions).toHaveBeenCalledWith(ref);
    expect(api.StartChatRemove).toHaveBeenCalledWith({ server: "vps", team: "", space: "personal", ids: ["claude:a"] });
  });

  it("expone el servidor propio con los mismos nombres y argumentos (las frases, sueltas)", async () => {
    const api = {
      Servers: vi.fn(async () => []), ServerChecks: vi.fn(async () => []), HubList: vi.fn(async () => ({ server: "vps", space: "personal", chats: [] })),
      Deliveries: vi.fn(async () => []), StartServerSetup: vi.fn(async () => "op-1"),
      StartServerRemove: vi.fn(async () => "op-3"), StartServerCheck: vi.fn(async () => "op-4"), StartPush: vi.fn(async () => "op-5"),
      StartPull: vi.fn(async () => "op-6"), StartAccountPush: vi.fn(async () => "op-7"), StartAccountPull: vi.fn(async () => "op-8"),
      TeamList: vi.fn(async () => []), HubPushPreview: vi.fn(async () => ({ server: "vps-acme", team: "acme", chats: [], behind: 0, unchanged: 0,
        withMemory: false, warnings: [] })), StartTeamInit: vi.fn(async () => "op-9"), StartTeamJoin: vi.fn(async () => "op-10"),
      StartTeamMembers: vi.fn(async () => "op-11"),
    };
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    const pull = { server: "vps", tool: "", account: "", ids: [], cwd: "", team: "", space: "personal" };
    const setup = { admin: "root@vps", name: "", user: "", default: false, team: "", member: "", memberKey: "", removeMember: "" };
    const push = { server: "vps", space: "", tool: "claude", account: "", mode: "token" as const, ttlHours: 24, keep: false };
    await b.Servers();
    await b.ServerChecks("vps");
    await b.HubList(pull);
    await b.Deliveries("vps", "personal");
    await b.StartServerSetup(setup);
    await b.StartServerRemove("vps", true);
    await b.StartServerCheck("vps");
    await b.StartPush({ server: "vps", tool: "claude", account: "", ids: ["a"], withMemory: false, team: "", space: "personal" });
    await b.StartPull(pull);
    await b.StartAccountPush(push, "frase de entrega");
    await b.StartAccountPull({ server: "vps", space: "personal", delivery: "d-1", tool: "", account: "" }, "frase de entrega");
    expect(api.StartServerSetup).toHaveBeenCalledWith(setup);
    expect(api.Deliveries).toHaveBeenCalledWith("vps", "personal");
    expect(api.StartServerRemove).toHaveBeenCalledWith("vps", true);
    expect(api.HubList).toHaveBeenCalledWith(pull);
    expect(api.StartAccountPush).toHaveBeenCalledWith(push, "frase de entrega");
    expect(api.StartAccountPull).toHaveBeenCalledWith({ server: "vps", space: "personal", delivery: "d-1", tool: "", account: "" }, "frase de entrega");
    const teamPush = { server: "vps-acme", tool: "claude", account: "", ids: [], withMemory: true, team: "acme", space: "" };
    await b.TeamList();
    await b.HubPushPreview(teamPush);
    await b.StartTeamInit({ team: "acme", name: "", admin: "root@vps", server: "" }, "frase del grupo");
    await b.StartTeamJoin({ team: "acme", name: "Ana", host: "vps", server: "vps-acme" }, "");
    expect(api.HubPushPreview).toHaveBeenCalledWith(teamPush);
    expect(api.StartTeamInit).toHaveBeenCalledWith({ team: "acme", name: "", admin: "root@vps", server: "" }, "frase del grupo");
    expect(api.StartTeamJoin).toHaveBeenCalledWith({ team: "acme", name: "Ana", host: "vps", server: "vps-acme" }, "");
    const members = { ...setup, team: "acme" };
    expect(await b.StartTeamMembers(members)).toBe("op-11");
    expect(api.StartTeamMembers).toHaveBeenCalledWith(members);
  });

  it("expone tu llave ssh y salir de un grupo con los mismos nombres y argumentos", async () => {
    const key = { found: true, path: "/home/u/.ssh/id_ed25519.pub", public: "ssh-ed25519 AAAA copysse", type: "ssh-ed25519" };
    const api = { SSHKey: vi.fn(async () => key), StartSSHKeyCreate: vi.fn(async () => "op-1"), StartTeamLeave: vi.fn(async () => "op-2") };
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    await expect(b.SSHKey()).resolves.toEqual(key);
    await expect(b.StartSSHKeyCreate()).resolves.toBe("op-1");
    await expect(b.StartTeamLeave("vps-acme")).resolves.toBe("op-2");
    expect(api.StartSSHKeyCreate).toHaveBeenCalledWith();
    expect(api.StartTeamLeave).toHaveBeenCalledWith("vps-acme");
  });

  it("expone conectar, los workspaces y lo suelto con los mismos nombres y argumentos (contraseña y frases, sueltas)", async () => {
    const connect = { name: "vps", target: "mael@vps", port: 2222, identity: "/k" };
    const push = { server: "vps", kind: "chat" as const, plain: false, label: "x", tool: "claude", account: "", ids: ["a"], withMemory: false, refs: [], withSecrets: false, mode: "token" as const, ttlHours: 0, keep: false };
    const pull = { server: "vps", id: "l-1", tool: "", account: "", cwd: "", replace: false, allowPlugin: false };
    const calls: [keyof (ConnectMethods & WorkspaceMethods), unknown[]][] = [
      ["LocalSSHKeys", []], ["SSHHosts", []], ["PickSSHKey", []], ["SelectServer", ["vps"]], ["ServerDisconnect", ["vps"]], ["StartServerConnect", [connect, "contraseña"]],
      ["StartServerInstallKey", ["vps", ""]], ["StartServerForget", ["vps"]], ["ServerSummary", ["vps"]], ["Workspaces", ["vps", true]], ["StartWorkspaceNew", ["vps", "notas", false, ""]],
      ["StartWorkspaceOpen", ["vps", "personal", "frase"]], ["StartWorkspaceNewRecovery", ["vps", "notas", "/r.txt"]], ["StartWorkspacePair", ["vps", "notas"]],
      ["StartWorkspaceOpenCode", ["vps", "notas", "7K3Q-9VXM-2TAB"]], ["StartWorkspaceRemove", ["vps", "notas"]], ["LooseList", ["vps"]], ["StartLoosePush", [push, "frase"]],
      ["StartLoosePull", [pull, "frase"]], ["StartLooseRemove", ["vps", ["l-1"]]],
    ];
    const api = Object.fromEntries(calls.map(([name]) => [name, vi.fn(async () => name)]));
    window.go = { desktop: { API: api } };
    const b = createWailsBridge();
    for (const [name, args] of calls) {
      await expect((b[name] as (...a: unknown[]) => Promise<unknown>)(...args)).resolves.toBe(name);
      expect(api[name]).toHaveBeenCalledWith(...args);
    }
  });

  it("expone toda la gestión con los mismos nombres y argumentos", async () => {
    const ref = { tool: "claude", account: "", id: "a" };
    const ext = { tool: "claude", account: "", scope: "account" as const, kind: "skill" as const, name: "x", origin: "user" as const, project: "" };
    const list = { tool: "", account: "", project: "", open: false, sort: "" as const, olderThanDays: 90 };
    const calls: [keyof ManageMethods, unknown[]][] = [
      ["ChatsList", [list]], ["ChatInfo", [ref]], ["ChatShow", [ref, -20, 0]], ["StartChatsRemove", [[ref]]], ["StartChatsPrune", [list]], ["ChatsTrash", []],
      ["StartTrashRestore", [["t-1"]]], ["StartTrashEmpty", [0]], ["ExtList", [""]], ["ExtMatrix", ["claude"]], ["ExtShow", [ext, "SKILL.md"]],
      ["StartExtCopy", [{ refs: [ext], toTool: "codex", toAccount: "", replace: false, withSecrets: false, allowPlugin: false }]], ["ExtInspect", ["/x", 2, "SKILL.md"]], ["DefaultExtExportPath", ["claude"]],
      ["StartExtExport", [{ refs: [ext], withSecrets: true, out: "" }, "frase del paquete"]], ["StartExtImport", [{ path: "/x", toTool: "", toAccount: "", replace: false, withSecrets: false, allowPlugin: false }, ""]],
      ["StartExtRemove", [[ext]]], ["ExtTrash", []], ["StartExtTrashRestore", [["x-1"]]], ["StartExtTrashRecover", [["x-1"]]], ["StartExtTrashEmpty", [30]], ["ExtFavorites", []], ["ExtFavoriteSet", ["skill", "x", true]],
      ["StartExtPush", [{ server: "", space: "notas", refs: [ext], fav: false, fromTool: "", fromAccount: "", replace: false, withSecrets: false }]],
      ["StartExtPull", [{ server: "", space: "notas", refs: ["claude:skill:x@2"], fav: false, all: false, toTool: "", toAccount: "", replace: false, allowPlugin: false }]], ["ExtRemoteList", ["vps", "personal"]],
      ["ExtRemoteShow", ["vps", "personal", "claude:skill:x@2", ""]], ["StartExtRemoteRemove", [{ server: "vps", space: "personal", refs: ["claude:skill:x@2"] }]], ["ServerSessions", ["vps", true]],
      ["ServerSessionAttach", ["vps", "h-1"]], ["StartServerSessionStop", ["vps", "claude:42@1"]], ["StartServerSessionRemove", ["vps", "claude:a"]], ["ServerStatus", ["vps"]],
      ["StartCopysseUpdate", ["vps"]], ["StartDeliveryRemove", ["vps", "d-1"]], ["ServerChatShow", [{ server: "vps", team: "", space: "personal", tool: "claude", id: "a", rev: 0, from: 1, limit: 0 }]],
      ["DeviceShow", []], ["StartDeviceRename", ["torre"]],
    ];
    const api = Object.fromEntries(calls.map(([m]) => [m, vi.fn(async (..._args: unknown[]): Promise<unknown> => m)]));
    window.go = { desktop: { API: api } };
    const b = createWailsBridge() as unknown as Record<string, (...args: unknown[]) => Promise<unknown>>;
    for (const [m, args] of calls) {
      await expect(b[m]!(...args)).resolves.toBe(m);
      expect(api[m]).toHaveBeenCalledWith(...args);
    }
  });

  it("openURL usa runtime.BrowserOpenURL solo con https:// y sin runtime no falla", () => {
    const BrowserOpenURL = vi.fn();
    window.runtime = { EventsOn: vi.fn(), OnFileDrop: vi.fn(), OnFileDropOff: vi.fn(), BrowserOpenURL };
    const b = createWailsBridge();
    b.openURL("https://claude.ai/oauth/authorize?x=1");
    b.openURL("javascript:alert(1)");
    b.openURL("http://claude.ai");
    expect(BrowserOpenURL).toHaveBeenCalledTimes(1);
    expect(BrowserOpenURL).toHaveBeenCalledWith("https://claude.ai/oauth/authorize?x=1");
    delete window.runtime;
    expect(() => b.openURL("https://claude.ai")).not.toThrow();
  });

  it("normaliza los rechazos a { message }", async () => {
    window.go = { desktop: { API: { Tools: () => Promise.reject("falló el puente") } } };
    await expect(createWailsBridge().Tools()).rejects.toEqual({ message: "falló el puente" });
    delete window.go;
    await expect(createWailsBridge().Doctor()).rejects.toHaveProperty("message");
  });

  it("se suscribe a los siete eventos de operación y se desuscribe", () => {
    const offs: ReturnType<typeof vi.fn>[] = [];
    const handlers = new Map<string, (p: unknown) => void>();
    window.runtime = {
      EventsOn: (name, cb) => { handlers.set(name, cb); const off = vi.fn(); offs.push(off); return off; },
      OnFileDrop: vi.fn(),
      OnFileDropOff: vi.fn(),
    };
    const got: unknown[] = [];
    const off = createWailsBridge().onOpEvent((ev) => got.push(ev));
    expect([...handlers.keys()]).toEqual(["op:review", "op:confirm", "op:choose", "op:open_url", "op:input", "op:done", "op:error"]);
    handlers.get("op:done")!({ opId: "1", lines: [], resume: [] });
    expect(got).toEqual([{ type: "op:done", payload: { opId: "1", lines: [], resume: [] } }]);
    off();
    offs.forEach((o) => expect(o).toHaveBeenCalled());
  });

  it("elige el simulado con --mode mock o VITE_MOCK=1", () => {
    expect(isMockMode({ MODE: "mock" })).toBe(true);
    expect(isMockMode({ MODE: "development", VITE_MOCK: "1" })).toBe(true);
    expect(isMockMode({ MODE: "production" })).toBe(false);
  });
});
