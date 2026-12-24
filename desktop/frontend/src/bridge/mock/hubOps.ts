// Guiones simulados de Servidor → Conversaciones (push/pull, en tu espacio o en un grupo) y de las entregas
// de cuenta. Pista: la frase de entrega «frase incorrecta» falla como en el backend (no revela nada y la entrega
// vuelve a su sitio). Al bajar de un grupo una conversación de otra persona, el comando es el de rama.
import type { AccountPullReq, AccountPushReq, Delivery, HubChat, PullReq, PushReq } from "../serverTypes";
import type { DeliveryInfo } from "../sessionTypes";
import type { Step } from "./runner";
import { chatLine, count, info, pick, PROJECTS, PULLABLE, PUSHABLE, settle, spaceHead } from "./hubShared";
import type { MockState } from "./state";
import { ME } from "./teamData";
import { teamPushSteps } from "./teamHubOps";

export function hubList(st: MockState, req: PullReq) {
  const srv = st.server(req.server);
  const space = st.spaceOf(req);
  return { server: srv.name, space: req.team || space, chats: st.chatsOf(req.team, space).filter((c) => !req.tool || c.tool === req.tool) };
}

export function pushSteps(st: MockState, req: PushReq): Step[] {
  if (req.team) return teamPushSteps(st, req);
  const srv = st.server(req.server);
  const space = st.spaceOf(req);
  const chosen = pick(st, "", req.tool, req.ids, PUSHABLE, space);
  const head = spaceHead(srv.name, srv.target, "", space);
  const plain = !st.ws.find(srv.name, space).encrypted;
  if (chosen.length === 0) return [{ kind: "review", lines: [head, { kind: "ok", text: "No hay nada que subir: todo está al día." }] }, { kind: "done", lines: [{ kind: "ok", text: "Nada que subir." }] }];
  return [
    { kind: "review", lines: [head, plain ? { kind: "danger", text: "Se subirán SIN CIFRAR:" } : info("Se subirán (cifradas; el servidor no puede leerlas):"), ...chosen.map(chatLine)] },
    { kind: "confirm", danger: false, question: info(`¿Subir ${count(chosen.length)} a ${srv.name}?`) },
    { kind: "effect", run: () => { settle(st, "", chosen, space); st.ws.last[srv.name] = space; } },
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

/** De agy, la confirmación de peligro «experimental» (como Hub.pullAsks). */
function experimentalAsk(chosen: HubChat[]): Step[] {
  if (!chosen.some((c) => c.tool === "agy")) return [];
  return [{ kind: "confirm", danger: true, question: { kind: "danger",
    text: "Instalar conversaciones de Antigravity CLI es EXPERIMENTAL: puede que no se reanuden con otra cuenta ni en otro equipo. ¿Seguir?" } }];
}

/** El comando para seguir cada una; la de otra persona del grupo, como rama (ForkArgs). */
function resumeOf(c: HubChat, cwd: string, fork: boolean): string {
  const dir = `cd ${cwd || PROJECTS[c.project] || "/home/mael"} && `;
  if (c.tool === "codex") return dir + (fork ? `codex fork ${c.id}` : `codex resume ${c.id}`);
  return `${dir}${c.tool} --resume ${c.id}${fork ? " --fork-session" : ""}`;
}

export function pullSteps(st: MockState, req: PullReq): Step[] {
  const srv = st.server(req.server);
  const space = st.spaceOf(req);
  const chosen = pick(st, req.team, req.tool, req.ids, PULLABLE, space);
  if (chosen.length === 0) return [{ kind: "done", lines: [{ kind: "ok", text: "Nada que bajar." }] }];
  const fork = (c: HubChat) => req.team !== "" && c.by !== ME;
  return [
    { kind: "review", lines: [spaceHead(srv.name, srv.target, req.team, space), info("Se instalarán (con respaldo de lo que se reemplace):"), ...chosen.map(chatLine)] },
    { kind: "confirm", danger: false, question: info(`¿Instalar ${count(chosen.length)} de ${srv.name}?`) },
    ...experimentalAsk(chosen),
    ...destAsk(chosen, req.cwd),
    { kind: "install" },
    { kind: "effect", run: () => settle(st, req.team, chosen, space) },
    { kind: "done", resume: chosen.map((c) => resumeOf(c, req.cwd, fork(c))), resumeFork: chosen.map((c) => (fork(c) ? c.by : "")),
      lines: chosen.map((c) => ({ kind: "ok", text: `✓ Instalada ${c.id.slice(0, 8)} «${c.title}» de ${c.by} en la cuenta personal` })) },
  ];
}

const shareAsk = (noPassphrase = false): Step => ({ kind: "confirm", danger: true, question: { kind: "danger", text: noPassphrase
  ? "Va sin frase de entrega: quien tenga la llave de tu espacio (o su frase) y entre en el servidor puede usar tu cuenta. ¿Seguir?"
  : "Quien tenga el servidor y las dos frases (la del espacio y la de entrega) puede usar tu cuenta. ¿Seguir?" } });
const CREDS_ASK: Step = { kind: "confirm", danger: true, question: { kind: "danger",
  text: "Es «Copiar mi sesión»: cuando uno de los dos equipos renueve la sesión, el otro se quedará fuera. La llave de acceso (claude setup-token) no tiene ese problema. ¿Seguir?" } };

/** Sin frase de entrega: lo que se pierde (y, para varios equipos, otra vez). */
function noPassphraseAsks(req: AccountPushReq, delivery: DeliveryInfo): Step[] {
  if (!req.noPassphrase) return [];
  const ask = (id: string, text: string): Step => ({ kind: "confirm", id, danger: true, delivery, question: { kind: "danger", text } });
  return [
    ask("no_delivery_passphrase", "Sin la frase de entrega se pierde la segunda cerradura: quien entre en cualquiera de tus equipos conectados, o robe la llave de tu espacio, podrá abrir esta cuenta mientras no caduque ni se use. ¿Subirla sin frase?"),
    ...(req.keep ? [ask("keep_no_passphrase", "Sin frase y para varios equipos: hasta que caduque, cada equipo que tenga la llave de tu espacio puede instalar esta cuenta las veces que quiera. ¿Dejarla así?")] : []),
  ];
}

export function accountPushSteps(st: MockState, req: AccountPushReq, passphrase: string): Step[] {
  const srv = st.server(req.server);
  const space = st.spaceOf(req);
  if (req.noPassphrase && !st.ws.find(srv.name, space).encrypted) throw { message: `${space} va sin cifrar: una cuenta necesita ahí su frase de entrega` };
  if (!req.noPassphrase && passphrase.length < 12) throw { message: "la frase de paso debe tener al menos 12 caracteres" };
  const hours = req.ttlHours || 24;
  if (hours < 1 || hours > 168) throw { message: "la caducidad debe estar entre 1 hora y 7 días" };
  const id = `${req.noPassphrase ? "dn" : "d"}-${Math.random().toString(16).slice(2, 10)}`;
  const now = Date.now();
  const expiresAt = new Date(now + hours * 3_600_000).toISOString();
  const add = () => st.deliveries.unshift({ id, space, tool: req.tool, account: req.account || "default", mode: req.mode, from: "mael@fedora-pc",
    createdAt: new Date(now).toISOString(), expiresAt, keep: req.keep, state: "pending", usedBy: "", noPassphrase: req.noPassphrase === true });
  return [
    { kind: "review", lines: [info(`Dejar la sesión de ${req.tool} (cuenta ${req.account || "default"}) en ${srv.name}.`),
      info(req.noPassphrase ? "  Va cifrada solo con la llave de tu espacio, sin frase de entrega."
        : "  Va cifrada dos veces: con la llave del espacio y con una frase de entrega que no se guarda."),
      info(`  Caduca en ${hours} h; se borra del servidor en cuanto se instale en otro equipo.`)] },
    shareAsk(req.noPassphrase),
    ...noPassphraseAsks(req, { id, from: "mael@fedora-pc", createdAt: new Date(now).toISOString(), server: srv.name, tool: req.tool, account: req.account || "default", mode: req.mode, expiresAt, keep: req.keep }),
    ...(req.mode === "creds" ? [CREDS_ASK] : []),
    { kind: "effect", run: add },
    { kind: "done", lines: [{ kind: "ok", text: `✓ Sesión de ${req.tool} guardada en ${srv.name} (entrega ${id}, caduca en ${hours}h0m0s).` }] },
  ];
}

/** Una entrega sin frase nunca se elige sola ni se toma sin decirlo, y al revés ("" = concuerda). */
function disagrees(st: MockState, req: AccountPullReq, d: Delivery): string {
  const ids = st.deliveries.filter((x) => x.state === "pending");
  if (!req.delivery && (req.noPassphrase || ids.some((x) => x.noPassphrase))) return `di cuál se instala: una entrega sin frase nunca se elige sola. Pendientes: ${ids.map((x) => x.id).join(", ")}`;
  if (d.noPassphrase && !req.noPassphrase) return `la entrega ${d.id} va sin frase y no se pidió así: no se puede comprobar quién la dejó`;
  return !d.noPassphrase && req.noPassphrase ? `la entrega ${d.id} lleva frase y se pidió una sin frase` : "";
}

function unverifiedAsk(server: string, d: Delivery): Step[] {
  if (!d.noPassphrase) return [];
  const delivery: DeliveryInfo = { id: d.id, from: d.from, createdAt: d.createdAt, server, tool: d.tool, account: d.account, mode: d.mode, expiresAt: d.expiresAt, keep: d.keep };
  return [{ kind: "confirm", id: "unverified_delivery", danger: true, delivery, question: { kind: "danger",
    text: `La entrega ${d.id} va sin frase. Dice que la dejó ${d.from}, pero eso no se puede comprobar: cualquiera que tenga la llave de tu espacio pudo dejarla con OTRA cuenta, y entonces lo que hagas aquí quedaría en la suya. ¿Instalarla?` } }];
}

export function accountPullSteps(st: MockState, req: AccountPullReq, passphrase: string): Step[] {
  if (req.noPassphrase && passphrase) throw { message: "hay una frase de entrega escrita y se pidió una entrega sin frase: elige una de las dos cosas" };
  if (!passphrase && !req.noPassphrase) throw { message: "escribe la frase de entrega" };
  const d = st.deliveries.find((x) => x.space === st.spaceOf(req) && x.state === "pending" && (!req.delivery || x.id === req.delivery));
  if (!d) return [{ kind: "error", lines: [{ kind: "error", text: "la entrega ya no está: no hay entregas de cuenta pendientes en el servidor" }] }];
  const no = disagrees(st, req, d);
  if (no) return [{ kind: "error", lines: [{ kind: "error", text: no }] }];
  const wrong: Step = { kind: "error", lines: [{ kind: "error", text: "la frase de entrega no es correcta: la entrega vuelve a su sitio en el servidor" }] };
  const account = req.account || st.resolveAccount(d.tool, "");
  return [
    { kind: "review", lines: [info(`Instalar la sesión de ${d.tool} que dejó ${d.from} (cuenta ${d.account}, ${d.mode === "token" ? "llave de acceso" : "tu sesión (Copiar mi sesión)"}).`)] },
    shareAsk(d.noPassphrase),
    ...unverifiedAsk(st.server(req.server).name, d),
    ...(d.mode === "creds" ? [CREDS_ASK] : []),
    ...(passphrase === "frase incorrecta" ? [wrong] : [
      { kind: "install" } as Step,
      { kind: "effect", run: () => { d.state = "consumed"; d.usedBy = "mael@fedora-pc"; } } as Step,
      { kind: "done", lines: [{ kind: "ok", text: `${d.mode === "token" ? "Llave de acceso instalada" : "Sesión instalada"} en la cuenta ${account}.` },
        { kind: "ok", text: "✓ La entrega se borró del servidor." }] } as Step,
    ]),
  ];
}
