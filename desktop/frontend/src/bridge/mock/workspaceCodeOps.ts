// Guiones simulados de los códigos de un workspace. Pista: el código bueno es PAIR_CODE; otro bien escrito no es el último.
import type { Line } from "../types";
import type { Step } from "./runner";
import { newSpace } from "./spacesState";
import type { MockState } from "./state";

/** El que da «Dar acceso a otro equipo». */
export const PAIR_CODE = "7K3Q-9VXM-2TAB";
const ok = (text: string): Line => ({ kind: "ok", text });
const plain = (code: string) => code.replace(/[-\s]/g, "").toUpperCase();

export function workspacePairSteps(st: MockState, server: string, name: string): Step[] {
  const srv = st.server(server);
  const s = st.ws.find(srv.name, name);
  if (!s.open) return [{ kind: "error", lines: [{ kind: "error", text: `el workspace ${name} no está abierto en este equipo` }] }];
  return [{ kind: "done", secretCode: PAIR_CODE, lines: [ok(`✓ Código para abrir ${name} de ${srv.name} en otro equipo. Dura 10 minutos y vale una vez.`),
    { kind: "info", text: "  En el otro equipo: Servidor → Workspaces → Abrir → Tengo un código de otro equipo" },
    { kind: "warn", text: "! No lo mandes por un chat: con él y con acceso a esa cuenta del servidor se abre el workspace." }] }];
}

export function workspaceOpenCodeSteps(st: MockState, server: string, name: string, code: string): Step[] {
  const srv = st.server(server);
  const s = st.ws.find(srv.name, name);
  if (plain(code).length !== 12) throw { message: "eso no es un código de otro equipo: son 12 letras y números, como XXXX-XXXX-XXXX" };
  if (plain(code) !== plain(PAIR_CODE)) return [{ kind: "error", lines: [{ kind: "error", text: `el código no es el último que se generó para ${name}` }] }];
  return [{ kind: "effect", run: () => { s.open = true; st.ws.last[srv.name] = s.name; } },
    { kind: "done", lines: [ok(`✓ ${s.name} de ${srv.name}, abierto en este equipo. Es el que se usa desde ahora.`)] }];
}

export function workspaceRecoverySteps(st: MockState, server: string, name: string, path: string): Step[] {
  const srv = st.server(server);
  const list = (st.ws.spaces[srv.name] ??= []);
  if (list.some((s) => s.name === name)) return [{ kind: "error", lines: [{ kind: "error", text: `ya hay un workspace «${name}» en ${srv.name}` }] }];
  return [{ kind: "effect", run: () => { list.push(newSpace(name, true)); st.ws.last[srv.name] = name; } },
    { kind: "done", lines: [ok(`✓ Workspace ${name} creado en ${srv.name} (con frase). Es el que se usa desde ahora.`),
      { kind: "info", text: `  Su código de recuperación está en ${path}` },
      { kind: "warn", text: "! Guárdalo fuera de este equipo: es su frase. Sin él no se abre en otro equipo, y no se puede recuperar." }] }];
}
