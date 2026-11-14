// Guiones simulados de inicio de sesión. Los secretos se comprueban y se descartan: nunca se guardan.
import { baseName } from "../../lib/format";
import type { AuthExportMode, Line, TokenSetup } from "../types";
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
  if (token.trim().length < 8) throw { message: "El token está vacío o es demasiado corto." };
  const name = st.resolveAccount(tool, account);
  return [
    { kind: "review", lines: [info(`Se instalará un token en ${tool} (cuenta ${name || "predeterminada"}).`)] },
    { kind: "confirm", question: info("¿Reemplazar el inicio de sesión actual?"), danger: false },
    { kind: "install" },
    { kind: "effect", run: () => { st.tokens.add(`${tool}/${name}`); const a = st.findAccount(tool, name); if (a) { a.auth = "token"; a.loggedIn = true; } } },
    { kind: "done", lines: [{ kind: "ok", text: "Token instalado." }] },
  ];
}

export function authExportSteps(tool: string, account: string, mode: AuthExportMode, outReq: string, passphrase: string): Step[] {
  if (passphrase.length < MIN_PASSPHRASE) return shortPassphrase();
  const out = outReq || `/home/mael/${tool}-${account || "principal"}-${mode}-2026-11-14.copysse-auth`;
  return [
    { kind: "review", lines: [
      info(`Se exporta ${mode === "token" ? "el token" : "las credenciales completas"} de ${tool}.`),
      info(`Archivo cifrado: ${out}`),
      { kind: "warn", text: "Guarda la frase de paso aparte: sin ella el archivo no se puede abrir." },
    ] },
    { kind: "done", lines: [{ kind: "ok", text: `Archivo cifrado creado: ${out}` }] },
  ];
}

/**
 * Del nombre del archivo simulado ("<herramienta>-<cuenta>-<modo>-….copysse-auth") sale lo que en el
 * backend dice la carga cifrada. Solo es una convención del simulado.
 */
function payloadOf(path: string): { tool: string; account: string; mode: AuthExportMode } {
  const [tool = "", account = "", mode] = baseName(path).split("-");
  return { tool, account, mode: mode === "creds" ? "creds" : "token" };
}

/**
 * Como el backend: tool "" = la del archivo; account "" = la del archivo si existe aquí y, si no, la
 * principal. Tras instalar se ofrece borrar el archivo con una pregunta normal: "No" no es un fallo.
 */
export function authImportSteps(st: MockState, tool: string, account: string, path: string, passphrase: string): Step[] {
  if (!path.endsWith(".copysse-auth")) throw { message: "Ese archivo no es un .copysse-auth." };
  if (passphrase.length < MIN_PASSPHRASE) return shortPassphrase();
  const p = payloadOf(path);
  if (tool && tool !== p.tool) {
    return [{ kind: "error", lines: [{ kind: "error", text: `La carga es para ${p.tool}, no para ${tool}.` }] }];
  }
  const name = account || (st.findAccount(p.tool, p.account) ? p.account : st.resolveAccount(p.tool, ""));
  const installed: Line[] = [{ kind: "ok", text: `${p.mode === "token" ? "Token instalado" : "Credenciales instaladas"} en la cuenta ${name}.` }];
  return [
    { kind: "review", lines: [info(`Archivo: ${path}`), info(`Herramienta: ${p.tool}`), info(`Cuenta de destino: ${name}`)] },
    { kind: "confirm", question: { kind: "warn", text: "¿Instalar?" }, danger: p.mode === "creds" },
    { kind: "install" },
    { kind: "effect", run: () => { const a = st.findAccount(p.tool, name); if (a) a.loggedIn = true; } },
    { kind: "ask", question: info(`¿Borrar ${path} ahora?`), then: (yes) => [{ kind: "done", lines: [...installed, yes
      ? { kind: "ok", text: `Borrado ${path}. (En memorias USB y SSD el borrado no es seguro: no reutilices la frase de paso.)` }
      : { kind: "warn", text: `Recuerda borrar ${path} del medio donde lo trajiste.` }] }] },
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
      info(`Se enviará ${mode === "token" ? "la llave de acceso" : "tu inicio de sesión"} de ${tool} a ${host} por SSH.`),
      info(`En el otro equipo se guardará en la cuenta ${remoteAccount || "principal"}.`),
    ] },
    { kind: "confirm", question: info(`¿Enviar a ${host}?`), danger: false },
    { kind: "install" },
    { kind: "done", lines: [{ kind: "ok", text: `Enviado a ${host}.` }] },
  ];
}
