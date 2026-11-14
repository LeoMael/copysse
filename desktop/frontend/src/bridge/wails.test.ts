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

  it("normaliza los rechazos a { message }", async () => {
    window.go = { desktop: { API: { Tools: () => Promise.reject("falló el puente") } } };
    await expect(createWailsBridge().Tools()).rejects.toEqual({ message: "falló el puente" });
    delete window.go;
    await expect(createWailsBridge().Doctor()).rejects.toHaveProperty("message");
  });

  it("se suscribe a los cinco eventos de operación y se desuscribe", () => {
    const offs: ReturnType<typeof vi.fn>[] = [];
    const handlers = new Map<string, (p: unknown) => void>();
    window.runtime = {
      EventsOn: (name, cb) => { handlers.set(name, cb); const off = vi.fn(); offs.push(off); return off; },
      OnFileDrop: vi.fn(),
      OnFileDropOff: vi.fn(),
    };
    const got: unknown[] = [];
    const off = createWailsBridge().onOpEvent((ev) => got.push(ev));
    expect([...handlers.keys()]).toEqual(["op:review", "op:confirm", "op:choose", "op:done", "op:error"]);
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
