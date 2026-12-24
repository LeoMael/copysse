// Guiones simulados de server setup --team: preparar el usuario del grupo (copysse-<grupo>) y añadir o quitar la
// llave de un miembro. Como en el backend, no llevan frase: el usuario del grupo no tiene espacio personal.
import type { Server, ServerSetupReq } from "../serverTypes";
import type { Line } from "../types";
import type { Step } from "./runner";
import { sudoStep } from "./serverOps";
import type { MockState } from "./state";

export { sudoStep };

const info = (text: string): Line => ({ kind: "info", text });
const TARGET_RE = /^[\w.-]+@[\w.-]+$/;
const LABEL_RE = /^[a-z0-9][a-z0-9-]{0,31}$/;

/** <equipo>-<grupo>, como teamServerName en el backend. */
function serverName(host: string, team: string): string {
  const first = host.split(".")[0]!.toLowerCase().replace(/[^a-z0-9]/g, "-").replace(/^-+|-+$/g, "") || "servidor";
  return `${first.slice(0, 32 - team.length - 1).replace(/-+$/, "")}-${team}`;
}

export function teamServerOf(team: string, host: string, name: string): Server {
  return { name: name || serverName(host, team), target: `copysse-${team}@${host}`, port: 0, identity: "", hubDir: "~/.copysse-hub",
    default: false, lastUsed: false, connection: "connected", spaces: [team], team };
}

export function registerTeamServer(st: MockState, srv: Server): void {
  if (st.servers.some((s) => s.name === srv.name)) throw { message: `ya hay un servidor ${srv.name}` };
  st.servers.push(srv);
}

/** Lo que hará como root: crear o revisar el usuario del grupo y añadir (o quitar) una llave. */
export function teamSetupReview(admin: string, team: string, host: string, member: string, remove = false, key = ""): Step {
  const who = member || "mael";
  const what = remove ? `  • QUITAR la llave del miembro ${who} y cortar las sesiones abiertas del usuario`
    : key ? `  • añadir la llave de ${who} (${key}), limitada a la puerta` : `  • añadir la llave de este equipo como ${who}, limitada a la puerta`;
  return { kind: "review", lines: [
    info(`Preparar el usuario del grupo ${team} (copysse-${team}@${host}), conectando una vez como ${admin}:`),
    info(`  • crear (o revisar) el usuario copysse-${team}: sin contraseña, sin sudo, shell /bin/sh, carpeta 0700`),
    info("  • instalar la puerta del grupo: cada miembro solo podrá usar el almacén de este grupo (sin shell, pty ni reenvíos)"),
    info(what),
    { kind: "danger", text: `Orden como root: ssh -- ${admin} sudo -S -p '' sh -c '<script>' setup provision copysse-${team} .copysse-hub …` },
  ] };
}

function memberDone(req: ServerSetupReq): Line[] {
  const who = req.removeMember || req.member;
  return [
    { kind: "ok", text: `✓ Usuario copysse-${req.team} revisado` },
    { kind: "ok", text: req.removeMember ? `✓ ${who} ya no puede entrar (se cortaron las sesiones abiertas)` : `✓ Llave de ${who} añadida, limitada a la puerta del grupo` },
    info(`El grupo tiene ${req.removeMember ? 2 : 4} llaves con acceso.`),
  ];
}

/** StartTeamMembers: las llaves del grupo (las de sus miembros declarados, como etiquetas), sin cambiar nada. */
export function teamMembersSteps(st: MockState, req: ServerSetupReq): Step[] {
  const admin = req.admin.trim();
  if (!TARGET_RE.test(admin)) throw { message: "escribe el administrador del servidor (usuario@equipo)" };
  const team = st.teams.find((t) => t.team === req.team);
  if (!team) throw { message: `no hay ningún servidor para el grupo ${req.team}` };
  const keys = team.members.map((m) => m.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "") || "miembro");
  const host = admin.slice(admin.lastIndexOf("@") + 1);
  const lines: Line[] = keys.length === 0 ? [info(`El grupo ${req.team} (copysse-${req.team}@${host}) no tiene ninguna llave.`)]
    : [info(`Llaves del grupo ${req.team} (copysse-${req.team}@${host}), ${keys.length} miembros:`), ...keys.map((k) => info(`  • ${k}`))];
  return sudoStep(admin, [{ kind: "done", lines: [...lines, info("Tope del almacén: 10.0 GB.")], memberKeys: keys }]);
}

/** StartServerSetup con team: añadir (con su llave pública) o quitar un miembro. */
export function teamSetupSteps(st: MockState, req: ServerSetupReq): Step[] {
  const admin = req.admin.trim();
  if (!TARGET_RE.test(admin)) throw { message: "escribe el administrador del servidor (usuario@equipo)" };
  const label = req.removeMember || req.member;
  if (!LABEL_RE.test(label)) throw { message: `nombre de miembro no válido «${label}»: usa minúsculas, dígitos y '-' (máx. 32)` };
  if (!req.removeMember && !req.memberKey.endsWith(".pub")) throw { message: "elige la llave pública del miembro (un archivo .pub)" };
  const host = admin.slice(admin.lastIndexOf("@") + 1);
  if (!st.servers.some((s) => s.team === req.team)) throw { message: `no hay ningún servidor para el grupo ${req.team}` };
  return [
    teamSetupReview(admin, req.team, host, label, Boolean(req.removeMember), req.memberKey),
    { kind: "confirm", danger: true, question: { kind: "danger", text: `Se ejecutará como root en ${admin} la orden de arriba: crea o repara el usuario copysse-${req.team}. ¿Seguir?` } },
    ...sudoStep(admin, [{ kind: "install" }, { kind: "done", lines: memberDone(req) }]),
  ];
}
