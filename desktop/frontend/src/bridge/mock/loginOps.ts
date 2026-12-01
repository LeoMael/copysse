// Guiones simulados de iniciar sesión en una cuenta, crear varias cuentas y la comprobación real.
// Como el backend: el enlace no se abre solo y el código del navegador se comprueba y se descarta.
import { previewAccounts } from "../../lib/accounts";
import type { Line } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });
const LOGIN_URL = "https://claude.ai/oauth/authorize?code=true&client_id=copysse-login-simulado&state=xyz789";
export const MAX_NEW_ACCOUNTS = 10;

/** Pista para probar a mano: un código que contenga "fallo" termina con fallback (hacerlo en una terminal). */
export function accountLoginSteps(st: MockState, tool: string, account: string): Step[] {
  const acc = st.findAccount(tool, st.resolveAccount(tool, account));
  if (!acc) throw { message: `No existe la cuenta «${account}».` };
  return [
    { kind: "review", lines: [info(`Se inicia sesión en la cuenta que se abre con ${acc.command}.`)] },
    { kind: "openUrl", url: LOGIN_URL },
    {
      kind: "input", secret: true, prompt: info("Pega el código que muestra el navegador"),
      then: (code) => code.trim().length < 6 || code.includes("fallo")
        ? [{ kind: "error", fallback: true, lines: [{ kind: "error", text: "No se pudo iniciar sesión desde la app. Ve a Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso." }] }]
        : [
          { kind: "install" },
          { kind: "effect", run: () => { acc.loggedIn = true; acc.auth = "claude.ai"; acc.formatOnly = false; acc.sessionClosed = false; } },
          { kind: "done", lines: [{ kind: "ok", text: `Sesión iniciada en la cuenta ${acc.command}.` }] },
        ],
    },
  ];
}

export function addAccountsSteps(st: MockState, tool: string, count: number): Step[] {
  if (!Number.isInteger(count) || count < 1 || count > MAX_NEW_ACCOUNTS) {
    throw { message: `Elige entre 1 y ${MAX_NEW_ACCOUNTS} cuentas.` };
  }
  const planned = previewAccounts(tool, st.accounts, count);
  return [
    { kind: "review", lines: [info(`Se crean ${count === 1 ? "1 cuenta" : `${count} cuentas`} de ${tool}: ${planned.map((p) => p.command).join(", ")}`)] },
    { kind: "confirm", question: info(count === 1 ? "¿Crear la cuenta?" : `¿Crear las ${count} cuentas?`), danger: false },
    { kind: "effect", run: () => planned.forEach((p) => st.accounts.push({
      tool, name: p.name, command: p.command, email: "", emailSource: "", home: `/home/mael/.${tool}-${p.name}`,
      auth: "sin sesión", loggedIn: false, formatOnly: false, sessionClosed: false, sessions: 0, main: false, active: false,
    })) },
    { kind: "done", lines: planned.map((p) => ({ kind: "ok", text: `Cuenta creada: ${p.command}` })) },
  ];
}

/** Pista: la cuenta "trabajo" del simulado tiene una llave que el servicio rechaza (la queja real). */
export function liveCheckSteps(st: MockState, tool: string, account: string): Step[] {
  const acc = st.findAccount(tool, st.resolveAccount(tool, account));
  if (!acc) throw { message: `No existe la cuenta «${account}».` };
  if (!acc.loggedIn) return [{ kind: "error", lines: [{ kind: "warn", text: `La cuenta ${acc.command} no tiene sesión: inicia sesión primero.` }] }];
  const rejected = acc.name === "trabajo";
  return [
    { kind: "review", lines: [info(`Se envía una petición mínima al servicio con la cuenta ${acc.command}.`)] },
    rejected
      ? { kind: "error", lines: [{ kind: "error", text: "El servicio rechazó la llave guardada (401): no funciona. Vuelve a iniciar sesión." }] }
      : { kind: "done", lines: [{ kind: "ok", text: `El servicio respondió: la cuenta ${acc.command} funciona.` }] },
  ];
}
