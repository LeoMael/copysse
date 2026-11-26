import type { HandoffPlan } from "../../bridge/handoffTypes";
import type { Session } from "../../bridge/types";
import { chatsIn, EMPTY_HANDOFF, hintOf, inside, pickChat, recentProjects, relativeTo, requestOf, snapshotText } from "./handoffForm";

const s = (id: string, cwd: string, modTime: string, running = false): Session => ({ id, title: id, cwd, size: 1, modTime, running });
const SESSIONS = [
  s("a", "/p/api", "2026-11-14T09:00:00Z", true),
  s("b", "/p/api/sub", "2026-11-13T09:00:00Z"),
  s("c", "/p/web", "2026-11-12T09:00:00Z"),
  s("d", "/p/api", "2026-11-10T09:00:00Z"),
  s("e", "/p/apis", "2026-11-09T09:00:00Z"),
];

describe("Pasar el trabajo: proyectos, conversaciones y la petición", () => {
  it("las carpetas recientes, con cuántas conversaciones tiene cada una", () => {
    expect(recentProjects(SESSIONS, 3)).toEqual([{ dir: "/p/api", count: 2 }, { dir: "/p/api/sub", count: 1 }, { dir: "/p/web", count: 1 }]);
  });

  it("las conversaciones del proyecto incluyen sus subcarpetas, no las carpetas que solo empiezan igual", () => {
    expect(chatsIn(SESSIONS, "/p/api").map((x) => x.id)).toEqual(["a", "b", "d"]);
    expect(inside("/p/api/", "/p/api/sub")).toBe(true);
    expect(inside("/p/api", "/p/apis")).toBe(false);
    expect(relativeTo("/p/api", "/p/api/sub/x.env")).toBe("sub/x.env");
    expect(relativeTo("/p/api", "/p/api")).toBe("");
    expect(chatsIn(SESSIONS, "")).toEqual([]);
  });

  it("la conversación abierta ahora nunca se elige: se toma la más reciente que se pueda pasar", () => {
    const chats = chatsIn(SESSIONS, "/p/api");
    expect(pickChat(chats, "")?.id).toBe("b");
    expect(pickChat(chats, "a")?.id).toBe("b");
    expect(pickChat(chats, "d")?.id).toBe("d");
    expect(pickChat([SESSIONS[0]!], "")).toBeUndefined();
  });

  it("la petición lleva lo elegido y la cuenta del servidor sin espacios", () => {
    const req = requestOf({ ...EMPTY_HANDOFF, project: "/p/api", files: ["/p/api/.env"], replace: true }, "claude", "", "vps", "b", " otra ");
    expect(req).toEqual({ server: "vps", tool: "claude", account: "", project: "/p/api", chat: "b", remoteAccount: "otra", auth: "auto",
      snapshot: "", files: ["/p/api/.env"], replace: true });
  });

  it("la barra de acciones dice qué falta", () => {
    const plan = { ready: true, busy: false } as HandoffPlan;
    expect(hintOf("", undefined, "", undefined, undefined)).toBe("Elige el proyecto.");
    expect(hintOf("/p", undefined, "vps", undefined, undefined)).toMatch(/que no esté abierta/);
    expect(hintOf("/p", SESSIONS[1], "", undefined, undefined)).toMatch(/Prepara antes tu servidor/);
    expect(hintOf("/p", SESSIONS[1], "vps", undefined, "sin conexión")).toMatch(/No se pudo revisar/);
    expect(hintOf("/p", SESSIONS[1], "vps", { ...plan, ready: false, busy: true }, undefined)).toMatch(/reemplázalo/);
    expect(hintOf("/p", SESSIONS[1], "vps", { ...plan, ready: false }, undefined)).toMatch(/Comprobación/);
    expect(hintOf("/p", SESSIONS[1], "vps", plan, undefined)).toMatch(/lo confirmarás/);
    expect(snapshotText("git", 1)).toBe("Tu código, con 1 cambio sin guardar en git");
    expect(snapshotText("rsync", undefined)).toBe("El árbol entero");
  });
});
