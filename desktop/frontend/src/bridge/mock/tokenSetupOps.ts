// Guion simulado de "crear la llave automáticamente" (StartTokenSetup). Como el backend: la llave nunca
// sale de aquí (ni siquiera se inventa una), y el código del navegador se comprueba y se descarta.
import type { Line } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";

/** "ok": open_url → input → done. "fallback": falla tras abrir el navegador y pide el método manual. */
export type TokenSetupMode = "ok" | "fallback";

const info = (text: string): Line => ({ kind: "info", text });
const AUTH_URL = "https://claude.ai/oauth/authorize?code=true&client_id=copysse-simulado&state=abc123";

function fallback(text: string): Step[] {
  return [{ kind: "error", fallback: true, lines: [{ kind: "error", text }] }];
}

/** Pista para probar a mano: un código que contenga "fallo" termina con fallback. */
export function tokenSetupSteps(st: MockState, tool: string, account: string, mode: TokenSetupMode): Step[] {
  if (tool !== "claude") throw { message: `generar un token con ${tool}: no soportado por esta herramienta` };
  const name = st.resolveAccount(tool, account);
  if (mode === "fallback") {
    return [{ kind: "openUrl", url: AUTH_URL }, ...fallback("No se reconoció la salida de claude setup-token.")];
  }
  return [
    { kind: "openUrl", url: AUTH_URL },
    {
      kind: "input", secret: true, prompt: info("Pega el código que muestra el navegador"),
      then: (code) => code.trim().length < 6 || code.includes("fallo")
        ? fallback("Claude no aceptó el código del navegador.")
        : [
          { kind: "install" },
          { kind: "effect", run: () => { st.tokens.add(`${tool}/${name}`); } },
          { kind: "done", lines: [{ kind: "ok", text: "Llave guardada." }] },
        ],
    },
  ];
}
