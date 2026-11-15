// Guiones simulados de inicio de sesión. Los secretos se comprueban y se descartan: nunca se guardan.
import { suggestAccount } from "../../lib/accounts";
import { baseName } from "../../lib/format";
import type { Account, AuthExportMode, Line, TokenSetup } from "../types";
import { detectFile } from "./detect";
import type { Step } from "./runner";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });
const MIN_PASSPHRASE = 12;

function shortPassphrase(): Step[] {
  return [{ kind: "error", lines: [{ kind: "error", text: `La frase de paso debe tener al menos ${MIN_PASSPHRASE} caracteres.` }] }];
}

export function authStatusLines(st: MockState, tool: string, account: string): Line[] {
  const name = st.resolveAccount(tool, account);
  const acc = st.findAccount(tool, name);
  if (!acc) return [{ kind: "warn", text: `${tool} no tiene cuentas configuradas.` }];
  const ok = acc.loggedIn;
  return [
    { kind: ok ? "ok" : "warn", text: ok ? `Sesión iniciada: ${acc.auth}` : "Sin sesión iniciada." },
    info(`Cuenta: ${acc.name} (${acc.home})`),
    ...(acc.email ? [info(`Correo: ${acc.email}`)] : []),
  ];
}

export function tokenInstallSteps(st: MockState, tool: string, account: string, token: string): Step[] {
  // Como el backend: se extrae la llave de lo pegado (la salida entera de setup-token o solo la llave).
  if (!/sk-ant-oat\d{2}-[A-Za-z0-9_-]{20,}/.test(token)) {
    throw { message: "Lo que pegaste no contiene una llave válida. Pega la salida completa de claude setup-token; la llave empieza por sk-ant-oat." };
  }
  const name = st.resolveAccount(tool, account);
  return [
    { kind: "review", lines: [info(`Se instalará un token en ${tool} (cuenta ${name || "predeterminada"}).`)] },
    { kind: "confirm", question: info("¿Reemplazar el inicio de sesión actual?"), danger: false },
    { kind: "install" },
    { kind: "effect", run: () => { st.tokens.add(`${tool}/${name}`); const a = st.findAccount(tool, name); if (a) { a.auth = "token"; a.loggedIn = true; a.formatOnly = true; } } },
    { kind: "done", lines: [{ kind: "ok", text: "Token instalado." }] },
  ];
}

export function authExportSteps(tool: string, account: string, mode: AuthExportMode, outReq: string, passphrase: string): Step[] {
  if (passphrase.length < MIN_PASSPHRASE) return shortPassphrase();
  const out = outReq || `/home/mael/${tool}-${account || "principal"}-${mode}-2026-11-14.copysse-auth`;
  return [
    { kind: "review", lines: [
      info(`Se exporta ${mode === "token" ? "la llave de acceso" : "tu sesión (Copiar mi sesión)"} de ${tool}.`),
      info(`Archivo cifrado: ${out}`),
      { kind: "warn", text: "Guarda la frase de paso aparte: sin ella el archivo no se puede abrir." },
    ] },
    { kind: "done", lines: [{ kind: "ok", text: `Archivo cifrado creado: ${out}` }] },
  ];
}

/**
 * Del nombre del archivo simulado ("[cuenta-]<herramienta>-<cuenta>-<modo>-….copysse-auth") sale lo que en
 * el backend dice la carga cifrada. Si el nombre contiene "mismo-correo", la carga es del mismo correo que la
 * cuenta de destino. Solo es una convención del simulado.
 */
function payloadOf(path: string): { tool: string; account: string; mode: AuthExportMode; sameEmail: boolean } {
  const name = baseName(path).replace(/^cuenta-/, "");
  const [tool = "", account = "", mode] = name.split("-");
  return { tool, account, mode: mode === "creds" ? "creds" : "token", sameEmail: name.includes("mismo-correo") };
}

function deleteAsk(path: string, installed: Line[]): Step {
  return { kind: "ask", question: info(`¿Borrar ${path} ahora?`), then: (yes) => [{ kind: "done", lines: [...installed, yes
    ? { kind: "ok", text: `Borrado ${path}. (En memorias USB y SSD el borrado no es seguro: no reutilices la frase de paso.)` }
    : { kind: "warn", text: `Recuerda borrar ${path} del medio donde lo trajiste.` }] }] };
}

const CANCEL_STEP: Step = { kind: "error", lines: [{ kind: "warn", text: "Operación cancelada: no se cambió nada." }], canceled: true };

function replaceOption(a: Account, recommended: boolean) {
  return { id: `replace:${a.name}`, label: `Reemplazar ${a.command}${a.email ? ` (${a.email})` : ""}`, recommended,
    detail: a.loggedIn ? "Se sustituye su inicio de sesión. Antes se guarda una copia de respaldo." : "No tiene sesión iniciada: se instala ahí." };
}

/**
 * La cuenta de destino ya tiene sesión: reemplazar una de las cuentas de la herramienta, agregar una nueva
 * (siguiente número) o cancelar. Recomendada, como en el backend: la cuenta indicada explícitamente; si no,
 * una con el mismo correo que la carga; si no, "nueva".
 */
function chooseSteps(st: MockState, tool: string, target: Account, explicit: boolean, path: string, what: string, sameEmail: boolean): Step[] {
  const next = suggestAccount(tool, st.accounts);
  const mine = st.accounts.filter((a) => a.tool === tool);
  const incoming = sameEmail ? target.email.toLowerCase() : "";
  const same = incoming ? mine.find((a) => a.email.toLowerCase() === incoming) : undefined;
  const rec = explicit ? `replace:${target.name}` : same ? `replace:${same.name}` : "new";
  const who = target.email ? ` (${target.email})` : "";
  return [{
    kind: "choose",
    question: { kind: "warn", text: `La cuenta que se abre con ${target.command} ya tiene una sesión iniciada${who}. ¿Qué quieres hacer?` },
    options: [
      ...mine.map((a) => replaceOption(a, rec === `replace:${a.name}`)),
      { id: "new", label: `Agregar como cuenta nueva (${next.command})`, recommended: rec === "new",
        detail: `Se crea la cuenta ${next.command} con la configuración por defecto y se instala ahí. Las que ya tienes no se tocan.` },
      { id: "cancel", label: "Cancelar", recommended: false, detail: "No se cambia nada." },
    ],
    then: (id) => {
      const chosen = mine.find((a) => id === `replace:${a.name}`);
      if (chosen) {
        return [
          { kind: "install" },
          { kind: "effect", run: () => { chosen.loggedIn = true; chosen.sessionClosed = false; chosen.formatOnly = what === "Token instalado"; } },
          deleteAsk(path, [
            { kind: "ok", text: `${what} en la cuenta ${chosen.name}.` },
            info(`Copia de respaldo de la anterior en /home/mael/.local/state/copysse/respaldo/${chosen.name}`),
          ]),
        ];
      }
      if (id !== "new") return [CANCEL_STEP];
      return [
        { kind: "install" },
        { kind: "effect", run: () => st.accounts.push({ tool, name: next.name, command: next.command, email: "", emailSource: "", home: `/home/mael/.${tool}-${next.name}`,
          auth: "token", loggedIn: true, formatOnly: true, sessionClosed: false, sessions: 0, main: false, active: false }) },
        deleteAsk(path, [
          { kind: "ok", text: `${what} en la cuenta nueva ${next.name}.` },
          { kind: "ok", text: `Usa ${next.command} para abrirla; ${target.command} sigue abriendo la de antes.` },
        ]),
      ];
    },
  }];
}

/**
 * Como el backend: tool "" = la del archivo; account "" = la del archivo si existe aquí y, si no, la
 * principal. Si la cuenta de destino ya tiene sesión, se elige (op:choose) entre reemplazar cualquiera de
 * las cuentas de la herramienta, agregarla como cuenta nueva o cancelar. Tras instalar se ofrece borrar el archivo con una pregunta normal: "No" no es un fallo.
 */
export function authImportSteps(st: MockState, tool: string, account: string, path: string, passphrase: string): Step[] {
  if (detectFile(path).kind !== "account") throw { message: "Este archivo no contiene una cuenta de copysse." };
  if (passphrase.length < MIN_PASSPHRASE) return shortPassphrase();
  const p = payloadOf(path);
  if (tool && tool !== p.tool) {
    return [{ kind: "error", lines: [{ kind: "error", text: `La carga es para ${p.tool}, no para ${tool}.` }] }];
  }
  const name = account || (st.findAccount(p.tool, p.account) ? p.account : st.resolveAccount(p.tool, ""));
  const what = p.mode === "token" ? "Token instalado" : "Credenciales instaladas";
  const review: Step = { kind: "review", lines: [info(`Archivo: ${path}`), info(`Herramienta: ${p.tool}`), info(`Cuenta de destino: ${name}`)] };
  const target = st.findAccount(p.tool, name);
  if (target?.loggedIn) return [review, ...chooseSteps(st, p.tool, target, account !== "", path, what, p.sameEmail)];
  return [
    review,
    { kind: "confirm", question: { kind: "warn", text: "¿Instalar?" }, danger: p.mode === "creds" },
    { kind: "install" },
    { kind: "effect", run: () => { const a = st.findAccount(p.tool, name); if (a) { a.loggedIn = true; a.sessionClosed = false; if (p.mode === "token") { a.auth = "token"; a.formatOnly = true; } } } },
    deleteAsk(path, [{ kind: "ok", text: `${what} en la cuenta ${name}.` }]),
  ];
}

export function tokenSetup(st: MockState, tool: string, account: string): TokenSetup {
  const acc = st.findAccount(tool, st.resolveAccount(tool, account));
  // Como el backend: sin generador de tokens (authModes sin "token"), TokenSetupInfo falla.
  if (tool !== "claude") throw { message: `generar un token con ${tool}: no soportado por esta herramienta` };
  return {
    command: `${acc?.command ?? "claude"} setup-token`,
    intro: [info("Una llave de acceso (token) es un permiso que Claude Code crea para ti. Dura 1 año y es la forma oficial de usar tu cuenta en otro equipo.")],
    hasToken: st.tokens.has(`${tool}/${acc?.name ?? ""}`),
  };
}

export function authSendSteps(tool: string, host: string, remoteAccount: string, mode: AuthExportMode): Step[] {
  if (host.includes("sin-clave")) {
    return [{ kind: "error", lines: [{ kind: "error", text: `ssh ${host}: Permission denied (publickey,password).` }] }];
  }
  if (!/^[\w.-]+@[\w.-]+$/.test(host)) throw { message: "Escribe el otro equipo como usuario@equipo (por ejemplo, ana@portatil)." };
  return [
    { kind: "review", lines: [
      info(`Se enviará ${mode === "token" ? "la llave de acceso" : "tu sesión (Copiar mi sesión)"} de ${tool} a ${host} por SSH.`),
      info(`En el otro equipo se guardará en la cuenta ${remoteAccount || "principal"}.`),
    ] },
    { kind: "confirm", question: info(`¿Enviar a ${host}?`), danger: false },
    { kind: "install" },
    { kind: "done", lines: [{ kind: "ok", text: `Enviado a ${host}.` }] },
  ];
}
