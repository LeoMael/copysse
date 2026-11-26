// Guiones simulados de los grupos: crear (con su usuario en el servidor), unirse y dar el consentimiento.
// Pistas: el servidor simulado tiene los grupos «acme» y «diseno»; la frase «frase incorrecta» no abre ninguno.
// La frase del grupo se comprueba y se descarta: nunca se guarda.
import type { TeamEntry, TeamInitReq, TeamJoinReq } from "../teamTypes";
import type { Line } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";
import { REMOTE_TEAMS } from "./teamData";
import { registerTeamServer, sudoStep, teamServerOf, teamSetupReview } from "./teamSetupOps";

interface TeamServer { name: string; target: string }

const info = (text: string): Line => ({ kind: "info", text });
const error = (text: string): Step => ({ kind: "error", lines: [{ kind: "error", text }] });
const TEAM_RE = /^[a-z0-9-]{1,24}$/;

function checkTeam(team: string): void {
  if (!TEAM_RE.test(team) || team === "personal") throw { message: `nombre de grupo no válido «${team}»: usa minúsculas, dígitos y '-' (máx. 24)` };
}

const shareAsk = (team: string): Step => ({ kind: "confirm", danger: true, question: { kind: "danger",
  text: `Grupo ${team}: Las personas del grupo podrán leer las conversaciones completas, incluidas las salidas de comandos y los archivos que el agente leyó. Lo que subas al grupo no se puede retirar de quien ya lo bajó. ¿Seguir?` } });

const member = (name: string) => `${name || "mael"}@fedora-pc`;

function enrolled(t: TeamEntry, name: string, created: boolean): Line[] {
  const members = t.members.length === 1 ? "1 miembro" : `${t.members.length} miembros`;
  const chats = t.chats === 1 ? "1 conversación" : `${t.chats} conversaciones`;
  const out: Line[] = [{ kind: "ok", text: `✓ Estás en el grupo ${t.team} (${t.server}) como ${member(name)}: ${members} y ${chats}.` }];
  return created ? [...out, info("La frase del grupo no se guarda: dásela a cada miembro por un canal seguro.")] : out;
}

function join(t: TeamEntry, name: string): void {
  t.joined = true;
  t.consent = true;
  if (!t.members.includes(name || "mael")) t.members.push(name || "mael");
}

function initSteps(st: MockState, req: TeamInitReq, server: TeamServer | undefined): Step[] {
  if (!server) return [error(`no hay ningún servidor para el grupo ${req.team}: prepáralo con su administrador`)];
  if (st.teams.find((t) => t.team === req.team)?.joined) {
    return [error(`El grupo ${req.team} ya existe en el servidor: entra con «Unirme a un grupo» y su frase`)];
  }
  const add = () => {
    const t: TeamEntry = { team: req.team, server: server.name, target: server.target, joined: false, members: [], chats: 0, consent: false };
    join(t, req.name);
    st.teams = [...st.teams.filter((x) => x.team !== req.team), t];
    st.teamChats[req.team] = st.hubChats.filter((c) => c.tool === "claude").map((c) => ({ ...c, status: "local_only", statusLabel: "Solo aquí", by: "", project: "" }));
  };
  return [
    { kind: "review", lines: [info(`Crear el grupo ${req.team} en ${server.name} (${server.target}), con ${member(req.name)} como primer miembro.`),
      info("  La frase del grupo da acceso a todo lo que hay en él: compártela solo con sus miembros.")] },
    shareAsk(req.team),
    { kind: "effect", run: add },
    { kind: "done", lines: enrolled({ team: req.team, server: server.name, target: "", joined: true, members: [req.name || "mael"], chats: 0, consent: true }, req.name, true) },
  ];
}

export function teamInitSteps(st: MockState, req: TeamInitReq, passphrase: string): Step[] {
  checkTeam(req.team);
  if (passphrase.length < 12) throw { message: "la frase de paso debe tener al menos 12 caracteres" };
  if (!req.admin) return initSteps(st, req, st.servers.find((s) => s.team === req.team));
  const host = req.admin.slice(req.admin.lastIndexOf("@") + 1);
  const server = teamServerOf(req.team, host, req.server);
  return [
    teamSetupReview(req.admin, req.team, host, ""),
    { kind: "confirm", danger: true, question: { kind: "danger", text: `Se ejecutará como root en ${req.admin} la orden de arriba: crea o repara el usuario copysse-${req.team}. ¿Seguir?` } },
    ...sudoStep(req.admin, [{ kind: "effect", run: () => registerTeamServer(st, server) }, ...initSteps(st, req, server)]),
  ];
}

function joinTarget(st: MockState, req: TeamJoinReq): TeamEntry {
  if (req.host) {
    if (!req.server) throw { message: "nombre de servidor no válido \"\": usa minúsculas, dígitos y '-' (máx. 32)" };
    registerTeamServer(st, teamServerOf(req.team, req.host, req.server));
  }
  const server = st.servers.find((s) => s.team === req.team);
  if (!server) throw { message: `no hay ningún servidor para el grupo ${req.team}: únete con el equipo del servidor` };
  const t = st.teams.find((x) => x.team === req.team) ?? { team: req.team, server: server.name, target: server.target, joined: false, members: [], chats: 0, consent: false };
  if (!st.teams.includes(t)) st.teams.push(t);
  return t;
}

export function teamJoinSteps(st: MockState, req: TeamJoinReq, passphrase: string): Step[] {
  checkTeam(req.team);
  if (/[\r\n]/.test(passphrase)) throw { message: "la frase de paso no puede tener saltos de línea" };
  const t = joinTarget(st, req);
  if (!REMOTE_TEAMS.includes(req.team)) return [error(`El grupo ${req.team} todavía no existe en el servidor: lo crea quien lo administra, con «Crear grupo»`)];
  if (!t.joined && !passphrase) return [error("falta la frase de paso")];
  if (!t.joined && passphrase === "frase incorrecta") return [error(`abrir el espacio ${req.team}: la frase de paso no es correcta`)];
  return [
    { kind: "review", lines: [info(`Unirte al grupo ${req.team} en ${t.server} (${t.target}) como ${member(req.name)}.`),
      info("  La frase del grupo da acceso a todo lo que hay en él: compártela solo con sus miembros.")] },
    shareAsk(req.team),
    { kind: "effect", run: () => join(t, req.name) },
    { kind: "done", lines: enrolled({ ...t, members: t.members.includes(req.name || "mael") ? t.members : [...t.members, req.name || "mael"] }, req.name, false) },
  ];
}
