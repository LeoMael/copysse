import type { HubChat, SyncStatus } from "../bridge/serverTypes";
import { canPull, canPush, onlyHere, pending, sortChats, statusTone } from "./hubChats";

const chat = (id: string, status: SyncStatus): HubChat => ({ tool: "claude", id, title: id, project: "", status, statusLabel: "", size: 0, by: "" });

describe("conversaciones del servidor", () => {
  it("sube lo nuevo de aquí y trae lo nuevo del servidor; si se separaron, las dos cosas", () => {
    expect([canPush(chat("a", "local_only")), canPull(chat("a", "local_only"))]).toEqual([true, false]);
    expect([canPush(chat("a", "server_newer")), canPull(chat("a", "server_newer"))]).toEqual([false, true]);
    expect([canPush(chat("a", "diverged")), canPull(chat("a", "diverged"))]).toEqual([true, true]);
    expect([canPush(chat("a", "up_to_date")), canPull(chat("a", "up_to_date"))]).toEqual([false, false]);
    expect(statusTone("diverged")).toBe("warn");
  });

  it("cuenta lo pendiente y ordena primero lo que pide algo", () => {
    const list = [chat("ok", "up_to_date"), chat("sube", "local_newer"), chat("trae", "server_only")];
    expect(pending(list)).toEqual({ push: 1, localOnly: 0, pull: 1 });
    expect(pending([chat("aquí", "local_only"), chat("sube", "local_newer")])).toEqual({ push: 2, localOnly: 1, pull: 0 });
    expect([onlyHere(chat("a", "local_only")), onlyHere(chat("a", "local_newer"))]).toEqual([true, false]);
    expect(sortChats(list).map((c) => c.id)).toEqual(["trae", "sube", "ok"]);
  });
});
