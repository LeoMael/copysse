// Estado simulado de los workspaces, lo suelto y las llaves ssh. Nunca guarda secretos: de una frase solo se sabe si es la buena
// («frase incorrecta» no lo es nunca).
import type { LocalKey, SSHHost } from "../connectTypes";
import type { HubChat } from "../serverTypes";
import type { LooseItem } from "../workspaceTypes";
import { chat, initialHubChats, withStatus } from "./serverData";
import { ME } from "./teamData";

export interface MockSpace { name: string; encrypted: boolean; open: boolean; downgraded: boolean; plainOk: boolean; createdAt: string }

export const WRONG_PHRASE = "frase incorrecta";
const HOUR = 3_600_000;
const iso = (ms: number) => new Date(ms).toISOString().replace(/\.\d{3}Z$/, "Z");

export function newSpace(name: string, encrypted: boolean, open = true): MockSpace {
  return { name, encrypted, open, downgraded: false, plainOk: !encrypted, createdAt: iso(Date.now()) };
}

const KEYS: LocalKey[] = [
  { path: "/home/mael/.ssh/id_ed25519", name: "id_ed25519", type: "ed25519", fingerprint: "SHA256:uN3x8Qm0dZk1c5yVt7pLr2aHs9eBw4fGj6iKoTqXvYz", dedicated: false },
  { path: "/home/mael/.ssh/copysse_ed25519", name: "copysse_ed25519", type: "ed25519", fingerprint: "SHA256:a7Vb2Cn9Xm4Zl1Kj8Hg5Fd3Sa6Po0Iu9Yt2Re7Wq1Lk", dedicated: true },
];

const HOSTS: SSHHost[] = [
  { alias: "vps", user: "copysse", host: "vps.example.com", port: 22, identity: [], proxyJump: "", resolved: true, registered: "vps" },
  { alias: "casa", user: "mael", host: "192.168.1.20", port: 2222, identity: ["/home/mael/.ssh/id_ed25519"], proxyJump: "", resolved: true, registered: "" },
];

/** Lo suelto de ejemplo: una con frase (solo se ve lo que ve el servidor) y una libre. */
export function initialLoose(now = Date.now()): LooseItem[] {
  return [
    { id: "l-7c1d9a40", kind: "chat", mode: "passphrase", label: "para el portátil", size: 412_000, createdAt: iso(now - 3 * HOUR) },
    { id: "l-19be77f2", kind: "skill", mode: "plain", label: "", size: 18_000, createdAt: iso(now - 50 * HOUR), tool: "claude", title: "resumir", by: "mael@macbook" },
  ];
}

/** Lo de este equipo, sin subir a ese workspace. */
const unsent = () => initialHubChats().filter((c) => c.status !== "server_only").map((c) => withStatus({ ...c, by: "" }, "local_only"));

export class SpacesState {
  /** Por servidor, sus workspaces y el último usado. */
  spaces: Record<string, MockSpace[]> = { vps: [newSpace("personal", true)] };
  last: Record<string, string> = { vps: "personal" };
  /** Lo de cada workspace que no es «personal» frente a este equipo. */
  chats: Record<string, HubChat[]> = {};
  loose: LooseItem[] = [];
  keys: LocalKey[] = KEYS;
  hosts: SSHHost[] = HOSTS;
  /** Servidores que piden la contraseña hasta que se vuelve a conectar. */
  asking = new Set<string>();

  /** Como si ya tuvieras varios: uno sin cifrar y otro con frase que aquí no se abrió. */
  addSamples(): void {
    this.spaces.vps!.push(newSpace("notas", false), newSpace("trabajo", true, false));
    const there = [
      chat("claude", "1a2b3c4d-0000-4000-8000-000000000002", "Arreglar tests de pagos", "api", "up_to_date", 830_000, ME),
      chat("claude", "9c8d7e6f-0000-4000-8000-0000000000c1", "Notas de la reunión", "web", "server_only", 120_000, "mael@macbook"),
    ];
    this.chats.notas = [...there, ...unsent().filter((c) => !there.some((t) => t.id === c.id))];
    this.loose = initialLoose();
  }

  reach(server: string): void {
    if (this.asking.has(server)) throw { message: `el servidor pide la contraseña de ${server}: usa una llave o vuelve a conectar` };
  }

  /** El workspace nombrado o, con "", el último usado. */
  find(server: string, name: string): MockSpace {
    this.reach(server);
    const list = this.spaces[server] ?? [];
    const wanted = name || this.last[server] || "";
    const s = list.find((x) => x.name === wanted);
    if (!s) throw { message: wanted ? `no hay ningún workspace «${wanted}» en ${server}` : `elige un workspace de ${server}` };
    return s;
  }

  /** El mismo, listo para leerlo aquí. */
  opened(server: string, name: string): MockSpace {
    const s = this.find(server, name);
    if (s.encrypted && !s.open) throw { message: `el workspace ${s.name} va con frase y en este equipo no está abierto` };
    return s;
  }

  /** Lo que hay en un workspace nuevo: nada allí, y lo de aquí por subir. */
  chatsOf(name: string): HubChat[] {
    this.chats[name] ??= unsent();
    return this.chats[name]!;
  }
}
