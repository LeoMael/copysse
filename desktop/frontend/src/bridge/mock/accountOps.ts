// Guiones simulados de cuentas: añadir, quitar y usar.
import { defaultCommand } from "../../lib/accounts";
import { countText } from "../../lib/format";
import type { AddAccountReq, Line } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });

export function addAccountSteps(st: MockState, req: AddAccountReq): Step[] {
  if (!/^[a-z0-9][a-z0-9-]*$/.test(req.name)) {
    throw { message: "El nombre solo admite minúsculas, números y guiones." };
  }
  if (st.findAccount(req.tool, req.name)) {
    return [{ kind: "error", lines: [{ kind: "error", text: `Ya existe la cuenta «${req.name}» en ${req.tool}.` }] }];
  }
  const command = req.command || defaultCommand(req.tool, req.name);
  const home = `/home/mael/.${req.tool}-${req.name}`;
  return [
    { kind: "review", lines: [
      info(`Nueva cuenta «${req.name}» de ${req.tool} en ${home}`),
      info(`Comando: ${command}`),
      info(req.copy.length ? `Se copia de la principal: ${req.copy.join(", ")}` : "No se copia nada de la principal."),
    ] },
    { kind: "confirm", question: info("¿Crear la cuenta?"), danger: false },
    { kind: "effect", run: () => st.accounts.push({ tool: req.tool, name: req.name, command, email: "", emailSource: "", home, auth: "sin sesión", loggedIn: false, formatOnly: false, sessionClosed: false, sessions: 0, main: false, active: false }) },
    { kind: "done", lines: [{ kind: "ok", text: `Cuenta creada. Inicia sesión con: ${command}` }] },
  ];
}

/** " con su sesión" / " con sus 3 sesiones" / "" (sin sesiones). */
function sessionsText(n: number): string {
  if (n === 0) return "";
  return n === 1 ? " con su sesión" : ` con sus ${countText(n, "sesión", "sesiones")}`;
}

export function removeAccountSteps(st: MockState, tool: string, name: string, logout: boolean): Step[] {
  const acc = st.findAccount(tool, name);
  if (!acc) throw { message: `No existe la cuenta «${name}».` };
  if (acc.main) return [{ kind: "error", lines: [{ kind: "error", text: "La cuenta principal no se puede quitar." }] }];
  return [
    { kind: "review", lines: [
      { kind: "danger", text: `Se borrará ${acc.home}${sessionsText(st.accountsOf(tool).find((a) => a.name === name)?.sessions ?? 0)}.` },
      info(logout ? "Antes se cerrará la sesión en el proveedor." : "No se cierra la sesión en el proveedor."),
    ] },
    { kind: "confirm", question: { kind: "danger", text: `¿Quitar la cuenta «${name}»?` }, danger: true },
    { kind: "effect", run: () => st.removeAccount(tool, name) },
    { kind: "done", lines: [{ kind: "ok", text: `Cuenta «${name}» quitada.` }] },
  ];
}

export function switchAccountSteps(st: MockState, tool: string, name: string): Step[] {
  if (!st.findAccount(tool, name)) throw { message: `No existe la cuenta «${name}».` };
  return [
    { kind: "effect", run: () => st.useAccount(tool, name) },
    { kind: "done", lines: [{ kind: "ok", text: `Cuenta activa de ${tool}: ${name}` }] },
  ];
}
