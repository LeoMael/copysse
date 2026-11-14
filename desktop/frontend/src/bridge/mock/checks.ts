// Comprobaciones simuladas de Diagnóstico y sus arreglos seguros.
import type { Check } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";

/** Texto del botón de cada arreglo, como lo da el backend según la clase de arreglo. */
function fixLabel(fixId: string): string {
  if (!fixId) return "";
  return fixId === "install-cli" ? "Instalar comando de terminal" : "Corregir permisos";
}

function check(id: string, tool: string, level: Check["level"], title: string, detail = "", fixId = "", account = ""): Check {
  return { id, tool, account, level, title, detail, fixId, fixLabel: fixLabel(fixId) };
}

export function initialChecks(): Check[] {
  return [
    check("app", "", "ok", "copysse 1.4.0 funciona"),
    check("keyring", "", "ok", "El llavero del sistema está disponible"),
    check("path", "", "info", "El comando de terminal no está instalado",
      "Si quieres usar copysse desde la terminal, instálalo. La app no lo necesita.", "install-cli"),
    check("claude-bin", "claude", "ok", "Claude Code 2.1.40 está instalado"),
    check("claude-personal", "claude", "ok", "La cuenta «personal» tiene la sesión iniciada", "", "", "personal"),
    check("claude-read", "claude", "ok", "Las conversaciones se pueden leer"),
    check("claude-perm", "claude", "warn", "Otros usuarios pueden leer la carpeta de la cuenta «trabajo»",
      "Otros usuarios de este equipo podrían ver tus conversaciones y tu llave. Se arregla dejando la carpeta solo para ti.",
      "perm:claude:trabajo", "trabajo"),
    check("codex-bin", "codex", "ok", "Codex 0.98.0 está instalado"),
    check("codex-main", "codex", "ok", "La cuenta principal tiene la sesión iniciada"),
    check("opencode-bin", "opencode", "warn", "OpenCode no está instalado",
      "Solo importa si quieres traer conversaciones de OpenCode. Instálalo y vuelve a comprobar."),
    check("agy-exp", "agy", "error", "No se pudo leer una conversación de agy",
      "agy es experimental y cambió su formato. Las demás conversaciones no se ven afectadas."),
  ];
}

const FIXES: Record<string, { plan: string; done: string; note?: string }> = {
  "perm:claude:trabajo": { plan: "Se dejará /home/mael/.claude-trabajo solo para ti (permisos 700) y sus secretos en 600.", done: "Permisos arreglados." },
  "install-cli": { plan: "Se copiará el comando copysse a /home/mael/.local/bin.", done: "Comando de terminal instalado en /home/mael/.local/bin/copysse.",
    note: "Si una terminal nueva no lo encuentra, añade /home/mael/.local/bin a tu PATH." },
};

export function fixSteps(st: MockState, fixId: string): Step[] {
  const fix = FIXES[fixId];
  if (!fix) throw { message: "Ese arreglo ya no está disponible. Vuelve a comprobar." };
  return [
    { kind: "review", lines: [{ kind: "info", text: fix.plan }] },
    { kind: "confirm", question: { kind: "info", text: "¿Arreglarlo ahora?" }, danger: false },
    { kind: "effect", run: () => { st.checks = st.checks.map((c) => (c.fixId === fixId ? { ...c, level: "ok", fixId: "", fixLabel: "", detail: "" } : c)); } },
    { kind: "done", lines: [{ kind: "ok", text: fix.done }, ...(fix.note ? [{ kind: "info" as const, text: fix.note }] : [])] },
  ];
}
