// Estado en memoria del puente simulado. Nunca guarda secretos.
import type { Account, Check, Session, SessionList, Tool } from "../types";
import { initialAccounts, initialSessions, initialTools, SESSION_WARNINGS } from "./data";
import { initialChecks } from "./checks";
import { initialSetup } from "./setupOps";
import type { Delivery, HubChat, Server } from "../serverTypes";
import type { SSHKeyInfo, TeamEntry } from "../teamTypes";
import { MOCK_SSH_KEY } from "./memberOps";
import { initialDeliveries, initialHubChats, initialServerChecks, MOCK_SERVER } from "./serverData";
import { initialTeamChats, initialTeams, MOCK_TEAM_SERVERS } from "./teamData";
import type { HandoffEntry } from "../handoffTypes";
import { ManageState } from "./manageState";
import { SpacesState } from "./spacesState";
import { initialHandoffs, type CopysseState, type ServerUser } from "./handoffData";

export class MockState {
  tools: Tool[] = initialTools();
  accounts: Account[] = initialAccounts();
  sessions: Record<string, Session[]> = initialSessions();
  checks = initialChecks();
  setup = initialSetup();
  /** FirstRun(): true hasta preparar el equipo (por omisión, false). */
  firstRun = false;
  /** Cuentas con llave guardada ("herramienta/cuenta"). Solo el hecho, nunca la llave. */
  tokens = new Set<string>(["claude/trabajo"]);
  /** Servidor propio: registrados aquí, su revisión, lo que hay en el espacio y las entregas de cuenta. */
  servers: Server[] = [structuredClone(MOCK_SERVER), ...structuredClone(MOCK_TEAM_SERVERS)];
  serverChecks: Record<string, Check[]> = { vps: initialServerChecks() };
  hubChats: HubChat[] = initialHubChats();
  deliveries: Delivery[] = initialDeliveries();
  /** Grupos: los registrados aquí y lo que hay en cada uno frente a este equipo. */
  teams: TeamEntry[] = initialTeams();
  teamChats: Record<string, HubChat[]> = initialTeamChats();
  /** Tu llave pública ssh en este equipo (sin `noSshKey`, ya hay una). */
  sshKey: SSHKeyInfo = { ...MOCK_SSH_KEY };
  /** Pasar el trabajo: los traspasos en marcha y si el copysse del servidor está al día. */
  handoffs: HandoffEntry[] = initialHandoffs();
  copysse: CopysseState = "old";
  /** Con qué clase de usuario se entra en cada servidor (sin él, el dedicado). */
  serverUsers: Record<string, ServerUser> = {};
  /** Gestión (v0.4.0): papeleras, skills, lo abierto en el servidor y el nombre del equipo. */
  manage = new ManageState();
  /** Workspaces, lo suelto y las llaves ssh (v0.5.0). */
  ws = new SpacesState();
  /** El traspaso que pasó otro equipo ya se paró. */
  stoppedOther = false;

  /** El servidor nombrado o, con "", el último usado (o el fijado por defecto, o el primero). */
  server(name: string): Server {
    const own = this.servers.filter((x) => !x.team);
    const s = this.servers.find((x) => x.name === name) ?? (name ? undefined : own.find((x) => x.lastUsed) ?? own.find((x) => x.default) ?? own[0]);
    if (!s) throw { message: own.length || name ? `No hay ningún servidor «${name}».` : "No hay servidores: conecta uno en Servidor." };
    return s;
  }

  /** Pasa a ser el último usado. */
  selectServer(name: string): void {
    this.servers = this.servers.map((s) => (s.team ? s : { ...s, lastUsed: s.name === name }));
  }

  /** Se olvida en este equipo: el siguiente pasa a ser el que se usa. */
  dropServer(name: string): void {
    const gone = this.servers.find((s) => s.name === name);
    this.servers = this.servers.filter((s) => s !== gone);
    const next = this.servers.find((s) => !s.team);
    if (gone?.lastUsed && next) next.lastUsed = true;
  }

  /** Lo que hay en un workspace ("" = personal) o en el del grupo frente a este equipo. */
  chatsOf(team: string, space = ""): HubChat[] {
    if (team) return this.teamChats[team] ?? [];
    return space && space !== "personal" ? this.ws.chatsOf(space) : this.hubChats;
  }

  setChats(team: string, chats: HubChat[], space = ""): void {
    if (team) this.teamChats[team] = chats;
    else if (space && space !== "personal") this.ws.chats[space] = chats;
    else this.hubChats = chats;
  }

  /** El workspace de una petición (con un grupo, ninguno), comprobado que aquí se puede leer. */
  spaceOf(req: { server: string; space: string; team?: string }): string {
    return req.team ? "" : this.ws.opened(this.server(req.server).name, req.space).name;
  }

  team(name: string): TeamEntry {
    const t = this.teams.find((x) => x.team === name);
    if (!t) throw { message: `No hay ningún servidor para el grupo ${name}: únete en Servidor → Grupos → Unirme a un grupo.` };
    return t;
  }

  accountsOf(tool: string): Account[] {
    return this.accounts
      .filter((a) => tool === "" || a.tool === tool)
      .map((a) => ({ ...a, sessions: this.sessions[`${a.tool}/${a.name}`]?.length ?? 0 }));
  }

  findAccount(tool: string, name: string): Account | undefined {
    return this.accounts.find((a) => a.tool === tool && a.name === name);
  }

  /** "" = la cuenta principal de la herramienta (o ninguna si no tiene cuentas). */
  resolveAccount(tool: string, account: string): string {
    if (account) return account;
    return this.accounts.find((a) => a.tool === tool && a.main)?.name ?? "";
  }

  sessionKey(tool: string, account: string): string {
    return `${tool}/${this.resolveAccount(tool, account)}`;
  }

  listSessions(tool: string, account: string, project: string, all: boolean): SessionList {
    const key = this.sessionKey(tool, account);
    const items = (this.sessions[key] ?? []).filter((s) => all || !project || s.cwd === project);
    return { items, warnings: SESSION_WARNINGS[key] ?? [] };
  }

  addSessions(key: string, items: Session[]): void {
    const current = this.sessions[key] ?? [];
    const ids = new Set(items.map((s) => s.id));
    this.sessions[key] = [...items, ...current.filter((s) => !ids.has(s.id))];
  }

  useAccount(tool: string, name: string): void {
    this.accounts = this.accounts.map((a) => (a.tool === tool ? { ...a, active: a.name === name } : a));
  }

  removeAccount(tool: string, name: string): void {
    this.accounts = this.accounts.filter((a) => !(a.tool === tool && a.name === name));
    delete this.sessions[`${tool}/${name}`];
  }
}
