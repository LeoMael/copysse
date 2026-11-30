// El servidor propio sin React (se prueba aparte): destinos ssh, el nombre que propone copysse y su estado.
import type { Server, ServerSetupReq } from "../bridge/serverTypes";
import type { Check } from "../bridge/types";
import { checksStatus } from "./checks";
import type { Status } from "./status";

/** usuario@equipo (o un alias de ~/.ssh/config con usuario), como lo valida el backend. */
const TARGET_RE = /^[A-Za-z0-9_.%-]+@[A-Za-z0-9_.%:[\]-]+$/;

export function validTarget(t: string): boolean {
  return TARGET_RE.test(t.trim());
}

/** El equipo de usuario@equipo ("" si no lo hay). */
export function hostOf(target: string): string {
  const t = target.trim();
  const at = t.lastIndexOf("@");
  return at < 0 ? "" : t.slice(at + 1);
}

/** El nombre que le da copysse al servidor si no se elige otro (como serverNameFor en el backend). */
export function suggestedName(host: string): string {
  const first = host.toLowerCase().replace(/^\[|\]$/g, "").split(".")[0] ?? "";
  const name = first.replace(/[^a-z0-9]/g, "-").replace(/^-+|-+$/g, "").slice(0, 32);
  return name || "servidor";
}

/** El usuario dedicado que crea «Crear el usuario de copysse» (Preparar mi servidor). */
export const SERVER_USER = "copysse";

/** Preparar el usuario personal: sin nada de grupos (los campos de un grupo van vacíos). */
export const PERSONAL_SETUP: ServerSetupReq = { admin: "", name: "", user: "", default: false, team: "", member: "", memberKey: "", removeMember: "" };

/**
 * Mi servidor en pocas palabras (Inicio): sin preparar, sin conexión o lo que diga su revisión. undefined
 * mientras se comprueba.
 */
export function serverStatus(servers: Server[] | undefined, checks: Check[] | undefined, checkError: string | undefined): Status | undefined {
  if (!servers) return undefined;
  if (servers.length === 0) return { label: "Sin preparar", tone: "muted" };
  if (checkError) return { label: "Sin conexión", tone: "danger" };
  return checks && checksStatus(checks);
}
