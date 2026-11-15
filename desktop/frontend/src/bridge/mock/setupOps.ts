// Preparar este equipo (simulado): una sola confirmación al principio y nada que pida administrador.
import type { SetupItem } from "../setupTypes";
import type { Line } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });

export function initialSetup(): SetupItem[] {
  return [
    { id: "shell-functions", title: "Activar los comandos de las cuentas en la terminal",
      detail: "Añade una línea a ~/.bashrc para que claude2, claude-trabajo… funcionen en cualquier terminal nueva.",
      needed: true, needsAdmin: false, blocked: "" },
    { id: "keyring", title: "Guardar las llaves en el llavero del sistema",
      detail: "Las llaves de acceso se guardan cifradas en el llavero de tu usuario, no en archivos sueltos.",
      needed: false, needsAdmin: false, blocked: "" },
    { id: "ps-policy", title: "Permitir los comandos de copysse en PowerShell",
      detail: "Hace falta para abrir claude2, claude-trabajo… desde PowerShell.",
      needed: true, needsAdmin: false,
      blocked: "Tu empresa lo impide con una política del equipo. Pídeselo a quien administra este equipo; mientras tanto, usa la terminal de siempre." },
  ];
}

/** Opciones del mock: con ready no falta nada y, como el backend, FirstRun es false (la marca se guarda sola). */
export function initSetup(st: MockState, firstRun: boolean, ready: boolean): void {
  if (ready) st.setup = st.setup.map((s) => ({ ...s, needed: false, blocked: "" }));
  st.firstRun = firstRun && !ready;
}

export function setupSteps(st: MockState, ids: string[]): Step[] {
  const items = ids.map((id) => st.setup.find((s) => s.id === id));
  if (ids.length === 0) throw { message: "No elegiste nada que preparar." };
  if (items.some((s) => !s)) throw { message: "Ese elemento no está en la lista de preparación." };
  const chosen = items as SetupItem[];
  const blocked = chosen.find((s) => s.blocked);
  if (blocked) throw { message: `«${blocked.title}» no se puede hacer desde aquí.` };
  return [
    { kind: "review", lines: chosen.map((s) => info(s.title)) },
    { kind: "confirm", question: info("¿Preparar este equipo? No hará falta nada más después."), danger: false },
    { kind: "install" },
    { kind: "effect", run: () => { chosen.forEach((s) => { s.needed = false; }); st.firstRun = false; } },
    { kind: "done", lines: chosen.map((s) => ({ kind: "ok", text: `Hecho: ${s.title}` })) },
  ];
}
