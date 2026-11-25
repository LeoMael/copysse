// Guiones simulados de Conversaciones en tu servidor (push/pull) y de las entregas de cuenta. Pista: la frase
// de entrega «frase incorrecta» falla como en el backend (no revela nada y la entrega vuelve a su sitio).
import type { AccountPullReq, AccountPushReq, HubChat, PullReq, PushReq, SyncStatus } from "../serverTypes";
import type { Line } from "../types";
import type { Step } from "./runner";
import { withStatus } from "./serverData";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });
const PROJECTS: Record<string, string> = { api: "/home/mael/proyectos/api", web: "/home/mael/proyectos/web" };
const PUSHABLE: SyncStatus[] = ["local_only", "local_newer", "diverged"];
const PULLABLE: SyncStatus[] = ["server_only", "server_newer", "diverged"];
const chatLine = (c: HubChat): Line => info(`  ${c.tool}  «${c.title}»  ${c.statusLabel}`);

function pick(st: MockState, tool: string, ids: string[], states: SyncStatus[]): HubChat[] {
  return st.hubChats.filter((c) => (!tool || c.tool === tool) && (ids.length ? ids.includes(c.id) : states.includes(c.status)));
}

function settle(st: MockState, chosen: HubChat[]): void {
  const ids = new Set(chosen.map((c) => c.id));
  st.hubChats = st.hubChats.map((c) => (ids.has(c.id) ? withStatus({ ...c, by: c.by || "mael@fedora-pc" }, "up_to_date") : c));
}

export function hubList(st: MockState, req: PullReq) {
  const srv = st.server(req.server);
  return { server: srv.name, space: "personal", chats: st.hubChats.filter((c) => !req.tool || c.tool === req.tool) };
}

export function pushSteps(st: MockState, req: PushReq): Step[] {
  const srv = st.server(req.server);
  const chosen = pick(st, req.tool, req.ids, PUSHABLE);
  const head = info(`Servidor ${srv.name} (${srv.target}), espacio personal`);
  if (chosen.length === 0) return [{ kind: "review", lines: [head, { kind: "ok", text: "No hay nada que subir: todo está al día." }] }, { kind: "done", lines: [{ kind: "ok", text: "Nada que subir." }] }];
  return [
    { kind: "review", lines: [head, info("Se subirán (cifradas; el servidor no puede leerlas):"), ...chosen.map(chatLine)] },
    { kind: "confirm", danger: false, question: info(`¿Subir ${chosen.length === 1 ? "1 conversación" : `${chosen.length} conversaciones`} a ${srv.name}?`) },
    { kind: "effect", run: () => settle(st, chosen) },
    { kind: "done", lines: chosen.map((c) => ({ kind: "ok", text: `✓ Subida ${c.id.slice(0, 8)} «${c.title}»` })) },
  ];
}

/** Una conversación nueva aquí va a la carpeta que dice ella misma: el backend lo confirma como peligro. */
function destAsk(chosen: HubChat[], cwd: string): Step[] {
  const fresh = chosen.find((c) => c.status === "server_only");
  if (!fresh || cwd) return [];
  const dest = PROJECTS[fresh.project] ?? "/home/mael";
  return [{ kind: "confirm", danger: true, question: { kind: "danger", text: `La carpeta de destino sale de la conversación: ${dest}. ¿Instalarla ahí?` } }];
}

export function pullSteps(st: MockState, req: PullReq): Step[] {
  const srv = st.server(req.server);
  const chosen = pick(st, req.tool, req.ids, PULLABLE);
  if (chosen.length === 0) return [{ kind: "done", lines: [{ kind: "ok", text: "Nada que bajar." }] }];
  const resume = chosen.map((c) => `cd ${req.cwd || PROJECTS[c.project] || "/home/mael"} && ${c.tool} ${c.tool === "codex" ? "resume" : "--resume"} ${c.id}`);
  return [
    { kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), espacio personal`), info("Se instalarán (con respaldo de lo que se reemplace):"), ...chosen.map(chatLine)] },
    { kind: "confirm", danger: false, question: info(`¿Instalar ${chosen.length === 1 ? "1 conversación" : `${chosen.length} conversaciones`} de ${srv.name}?`) },
    ...destAsk(chosen, req.cwd),
    { kind: "install" },
    { kind: "effect", run: () => settle(st, chosen) },
    { kind: "done", resume, lines: chosen.map((c) => ({ kind: "ok", text: `✓ Instalada ${c.id.slice(0, 8)} «${c.title}» de ${c.by} en la cuenta personal` })) },
  ];
}

const SHARE_ASK: Step = { kind: "confirm", danger: true, question: { kind: "danger",
  text: "Quien tenga el servidor y las dos frases (la del espacio y la de entrega) puede usar tu cuenta. ¿Seguir?" } };
const CREDS_ASK: Step = { kind: "confirm", danger: true, question: { kind: "danger",
  text: "Es «Copiar mi sesión»: cuando uno de los dos equipos renueve la sesión, el otro se quedará fuera. La llave de acceso (claude setup-token) no tiene ese problema. ¿Seguir?" } };

export function accountPushSteps(st: MockState, req: AccountPushReq, passphrase: string): Step[] {
  const srv = st.server(req.server);
  if (passphrase.length < 12) throw { message: "la frase de paso debe tener al menos 12 caracteres" };
  const hours = req.ttlHours || 24;
  if (hours < 1 || hours > 168) throw { message: "la caducidad debe estar entre 1 hora y 7 días" };
  const id = `d-${Math.random().toString(16).slice(2, 10)}`;
  const now = Date.now();
  const add = () => st.deliveries.unshift({ id, tool: req.tool, account: req.account || "default", mode: req.mode, from: "mael@fedora-pc",
    createdAt: new Date(now).toISOString(), expiresAt: new Date(now + hours * 3_600_000).toISOString(), keep: req.keep, state: "pending", usedBy: "" });
  return [
    { kind: "review", lines: [info(`Dejar la sesión de ${req.tool} (cuenta ${req.account || "default"}) en ${srv.name}.`),
      info("  Va cifrada dos veces: con la llave del espacio y con una frase de entrega que no se guarda."),
      info(`  Caduca en ${hours} h; se borra del servidor en cuanto se instale en otro equipo.`)] },
    SHARE_ASK,
    ...(req.mode === "creds" ? [CREDS_ASK] : []),
    { kind: "effect", run: add },
    { kind: "done", lines: [{ kind: "ok", text: `✓ Sesión de ${req.tool} guardada en ${srv.name} (entrega ${id}, caduca en ${hours}h0m0s).` }] },
  ];
}

export function accountPullSteps(st: MockState, req: AccountPullReq, passphrase: string): Step[] {
  if (!passphrase) throw { message: "escribe la frase de entrega" };
  const d = st.deliveries.find((x) => x.state === "pending" && (!req.delivery || x.id === req.delivery));
  if (!d) return [{ kind: "error", lines: [{ kind: "error", text: "la entrega ya no está: no hay entregas de cuenta pendientes en el servidor" }] }];
  const wrong: Step = { kind: "error", lines: [{ kind: "error", text: "la frase de entrega no es correcta: la entrega vuelve a su sitio en el servidor" }] };
  const account = req.account || st.resolveAccount(d.tool, "");
  return [
    { kind: "review", lines: [info(`Instalar la sesión de ${d.tool} que dejó ${d.from} (cuenta ${d.account}, ${d.mode === "token" ? "llave de acceso" : "tu sesión (Copiar mi sesión)"}).`)] },
    SHARE_ASK,
    ...(d.mode === "creds" ? [CREDS_ASK] : []),
    ...(passphrase === "frase incorrecta" ? [wrong] : [
      { kind: "install" } as Step,
      { kind: "effect", run: () => { d.state = "consumed"; d.usedBy = "mael@fedora-pc"; } } as Step,
      { kind: "done", lines: [{ kind: "ok", text: `${d.mode === "token" ? "Llave de acceso instalada" : "Sesión instalada"} en la cuenta ${account}.` },
        { kind: "ok", text: "✓ La entrega se borró del servidor." }] } as Step,
    ]),
  ];
}
