// Puente simulado en memoria: datos realistas, eventos con retardo, preguntas de peligro y un fallo parcial.
// Pistas para probar a mano: un paquete cuyo nombre contenga "otro-equipo" trae el destino del paquete
// (pregunta de peligro antes del plan); uno con "parcial" termina en fallo parcial con carpeta de respaldo.
// Un .copysse-auth se lee por su nombre ("<herramienta>-<cuenta>-<token|creds>-…"), como si fuera la carga;
// importarlo en una cuenta con sesión iniciada pregunta (op:choose) si agregarla como nueva o reemplazar.
// DetectFile adivina el tipo por el nombre (ver detect.ts). StartTokenSetup: ver tokenSetupOps.ts. Iniciar sesión,
// crear varias cuentas y la comprobación real: ver loginOps.ts (la llave de «trabajo» la rechaza el servicio).
// Servidor propio: ver serverOps.ts, hubOps.ts y contentOps.ts (lo que hay allí; por omisión ya hay un VPS preparado; sin él, `noServer`).
// Conectar, workspaces y lo suelto: connectOps.ts, workspaceOps.ts y looseOps.ts.
// Grupos: ver teamOps.ts, teamHubOps.ts y teamSetupOps.ts (ya estás en «acme»; «diseno» está sin unirte); tu llave ssh
// y salir de un grupo, memberOps.ts. Pasar el trabajo al servidor: ver handoffOps.ts («web» ya está allí).
// Gestión (v0.4.0): conversaciones, chatOps.ts; skills, extOps.ts y extRemoteOps.ts; sesiones y estado del servidor, remoteSessionOps.ts.
import type { Bridge } from "../api";
import { accountOpsFor } from "./bridgeAccounts";
import { probeUsage, usageOf } from "./usageData";
import { PICKS, PROVISION, DOCTOR_LINES } from "./data";
import { detectFile } from "./detect";
import { OpEmitter } from "./emitter";
import { OpRunner, type Step } from "./runner";
import { inspectBundle } from "./inspect";
import { exportSteps, importSteps } from "./sessionOps";
import { MockState } from "./state";
import { accountLoginSteps, addAccountsSteps, liveCheckSteps } from "./loginOps";
import type { ServerUser } from "./handoffData";
import { initSetup, setupSteps } from "./setupOps";
import { serverOpsFor } from "./bridgeServer";
import { spaceOpsFor } from "./bridgeSpaces";
import { teamOpsFor } from "./bridgeTeam";
import { manageOpsFor } from "./bridgeManage";
import { handoffOpsFor } from "./bridgeHandoff";
import { tokenSetupSteps, type TokenSetupMode } from "./tokenSetupOps";

export interface MockOptions {
  /** Retardo entre eventos de una operación y de cada llamada (ms). */
  delayMs?: number;
  /** Cómo termina StartTokenSetup (por omisión, "ok"). */
  tokenSetup?: TokenSetupMode;
  /** FirstRun() devuelve true (se abre "Preparar este equipo" al arrancar), salvo con setupReady. */
  firstRun?: boolean;
  /** El equipo ya está listo: nada de SetupPlan hace falta (ni bloqueado). */
  setupReady?: boolean;
  /** Sin servidor propio registrado (Servidor ofrece «Conectar un servidor»). Los grupos siguen. */
  noServer?: boolean;
  /** Sin grupos registrados en este equipo. */
  noTeams?: boolean;
  /** Este equipo está en «acme» pero sin su consentimiento (no puede subir). */
  noConsent?: boolean;
  /** Este equipo aún no tiene llave ssh (Unirme a un grupo ofrece crearla). */
  noSshKey?: boolean;
  /** Sin ningún trabajo en el servidor (Inicio no enseña «Trabajando en tu servidor»). */
  noHandoffs?: boolean;
  /** El copysse del servidor ya está al día (sin «Subir copysse»). */
  copysseReady?: boolean;
  /** Con qué usuario se entra en el servidor (por omisión, el dedicado; unknown: no se pudo saber). */
  serverUser?: ServerUser;
  /** Sin ninguna conversación en este equipo. */
  noChats?: boolean;
  /** Sin ninguna skill, ni aquí ni en el servidor. */
  noSkills?: boolean;
  /** El servidor no tiene copysse, o es demasiado antiguo para decir qué hay abierto. */
  sessionsMissing?: "no_copysse" | "old_copysse";
  /** Además de «personal», uno sin cifrar («notas»), otro con frase sin abrir aquí («trabajo») y dos cosas sueltas. */
  manySpaces?: boolean;
  /** Tu servidor está conectado, pero sin ningún workspace. */
  noSpaces?: boolean;
  /** Tu servidor pide la contraseña hasta que se vuelve a conectar. */
  asksPassword?: boolean;
}

function droppedPaths(ev: DragEvent): string[] {
  return Array.from(ev.dataTransfer?.files ?? []).map((f) => `${PICKS.saveDir}/${f.name}`);
}

/** Como el onFileDrop de Wails: rutas de lo que se suelta en la ventana. */
function listenDrops(handler: (paths: string[]) => void): () => void {
  const listener = (ev: DragEvent) => {
    const paths = droppedPaths(ev);
    if (paths.length) handler(paths);
  };
  window.addEventListener("drop", listener);
  return () => window.removeEventListener("drop", listener);
}

/** El servidor de partida con otro usuario que el dedicado. */
function withServerUser(st: MockState, user: ServerUser): void {
  const srv = st.server("");
  srv.target = `mael@${srv.target.slice(srv.target.lastIndexOf("@") + 1)}`;
  st.serverUsers[srv.name] = user;
}

/** El estado de partida según las opciones (sin servidor, sin grupos…). */
function initialState(opts: MockOptions): MockState {
  const st = new MockState();
  initSetup(st, opts.firstRun ?? false, opts.setupReady ?? false);
  if (opts.noServer) st.servers = st.servers.filter((s) => s.team);
  if (opts.noTeams) { st.servers = st.servers.filter((s) => !s.team); st.teams = []; }
  if (opts.noConsent) st.team("acme").consent = false;
  if (opts.noSshKey) st.sshKey = { found: false, path: "", public: "", type: "" };
  if (opts.noHandoffs) st.handoffs = [];
  if (opts.copysseReady) st.copysse = "ok";
  if (opts.serverUser) withServerUser(st, opts.serverUser);
  if (opts.noChats) st.sessions = {};
  if (opts.noSkills) { st.manage.exts = []; st.manage.remoteExts = []; st.manage.favorites = []; }
  if (opts.manySpaces) st.ws.addSamples();
  if (opts.noSpaces) st.ws.spaces.vps = [];
  if (opts.asksPassword) { st.ws.asking.add("vps"); st.server("vps").connection = "closed"; }
  if (opts.sessionsMissing) st.manage.sessionsMissing = opts.sessionsMissing;
  return st;
}

/** Lo que se contesta a una operación en marcha. */
function repliesFor(runner: OpRunner, later: <T>(fn: () => T) => Promise<T>): Pick<Bridge, "Input" | "Answer" | "Choose" | "Cancel"> {
  return {
    Input: (opId, inputId, value) => later(() => runner.input(opId, inputId, value)),
    Answer: (opId, confirmId, yes) => later(() => runner.answer(opId, confirmId, yes)),
    Choose: (opId, chooseId, optionId) => later(() => runner.choose(opId, chooseId, optionId)),
    Cancel: (opId) => later(() => runner.cancel(opId)),
  };
}

export function createMockBridge(opts: MockOptions = {}): Bridge {
  const delayMs = opts.delayMs ?? 400;
  const st = initialState(opts);
  const emitter = new OpEmitter();
  const runner = new OpRunner(emitter, delayMs);
  const later = <T>(fn: () => T): Promise<T> =>
    new Promise((resolve, reject) => setTimeout(() => { try { resolve(structuredClone(fn())); } catch (e) { reject(e); } }, delayMs / 4));
  const op = (steps: () => Step[]) => later(() => runner.start(steps()));

  return {
    Tools: () => later(() => st.tools),
    Accounts: (tool) => later(() => st.accountsOf(tool)),
    AccountsUsage: (tool) => later(() => usageOf(st.accountsOf(tool))),
    AccountUsageProbe: (tool, name) => new Promise((resolve, reject) => setTimeout(() => {
      try { resolve(probeUsage(tool, name)); } catch (e) { reject(e); }
    }, delayMs)),
    Sessions: (tool, account, project, all) => later(() => st.listSessions(tool, account, project, all)),
    DefaultExportPath: (tool, account) =>
      later(() => `/home/mael/copysse/${tool}-${st.resolveAccount(tool, account) || "sesiones"}-2026-11-14.copysse`),
    DefaultAuthExportPath: (tool, account, mode) =>
      later(() => `/home/mael/${tool}-${st.resolveAccount(tool, account) || "principal"}-${mode}-2026-11-14.copysse-auth`),
    InspectBundle: (path) => later(() => inspectBundle(path)),
    DetectFile: (path) => later(() => detectFile(path)),
    Doctor: () => later(() => DOCTOR_LINES),
    ProvisionItems: (tool) => later(() => PROVISION[tool] ?? { all: [], defaults: [] }),
    PickFile: (title, pattern) => later(() => (title.includes("ssh privada") ? PICKS.sshKey : pattern.includes("auth") ? PICKS.authFile : pattern.includes("pub") ? PICKS.pubKey : PICKS.file)),
    PickDir: () => later(() => PICKS.dir),
    SaveFile: (_title, defaultName) => later(() => `${PICKS.saveDir}/${defaultName}`),
    StartExport: (req) => op(() => exportSteps(st, req)),
    StartImport: (req) => op(() => importSteps(st, req)),
    ...accountOpsFor(st, op),
    ...serverOpsFor(st, op, later),
    ...spaceOpsFor(st, op, later),
    ...teamOpsFor(st, op, later),
    ...handoffOpsFor(st, op, later),
    ...manageOpsFor(st, op, later),
    SetupPlan: () => later(() => st.setup),
    FirstRun: () => later(() => st.firstRun),
    StartSetup: (ids) => op(() => setupSteps(st, ids)),
    StartAccountLogin: (tool, account) => op(() => accountLoginSteps(st, tool, account)),
    StartAddAccounts: (tool, count) => op(() => addAccountsSteps(st, tool, count)),
    StartLiveCheck: (tool, account) => op(() => liveCheckSteps(st, tool, account)),
    StartTokenSetup: (tool, account) => op(() => tokenSetupSteps(st, tool, account, opts.tokenSetup ?? "ok")),
    ...repliesFor(runner, later),
    onOpEvent: (handler) => emitter.on(handler),
    onFileDrop: listenDrops,
    // En el simulado no se abre nada: la pantalla muestra igualmente el botón "Abrir enlace".
    openURL: () => {},
  };
}
