// Límites de uso de cada cuenta (Gestión → Cuentas e Inicio). Mismo nombre en Go (internal/desktop/bindings_usage.go).

/** Un límite: lo gastado y cuándo se renueva. Porcentajes de 0 a 100. */
export interface UsageWindow {
  kind: "5h" | "week" | "other";
  /** Modelos a los que se limita («Opus», «Sonnet»…); "" = todos. */
  scope: string;
  /** Lo que dura la ventana (0 = no se sabe). */
  minutes: number;
  usedPercent: number;
  leftPercent: number;
  /** RFC 3339; "" = no se sabe o aún no empezó a gastarse. */
  resetsAt: string;
  /** Se renovó después de apuntarse el dato: lo gastado ya no cuenta. */
  renewed: boolean;
}

/**
 * Los límites de una cuenta, tal como la herramienta los dejó en disco la última vez que habló con su servidor
 * (o, con AccountUsageProbe, lo que diga su servidor ahora mismo). state: "ok" (hay dato), "no_data" (aún no lo apuntó), "unsupported" (la
 * herramienta no lo deja en disco), "live" (no lo apunta, pero se le pregunta en vivo con AccountUsageProbe) o
 * "error" (con el texto en `error`).
 */
export interface AccountUsage {
  tool: string;
  name: string;
  state: "ok" | "no_data" | "unsupported" | "live" | "error";
  /** Se pregunta en vivo (Antigravity): la respuesta de AccountUsageProbe es de ahora mismo. */
  live: boolean;
  /**
   * Se le puede preguntar en vivo con AccountUsageProbe aunque lo apunte en disco (Claude, Codex): lo apuntado puede ir
   * atrasado (p. ej. decir que queda todo cuando ya se gastó).
   */
  canProbe: boolean;
  /** Cuándo lo apuntó la herramienta (RFC 3339; "" = no se sabe). */
  readAt: string;
  plan: string;
  windows: UsageWindow[];
  error: string;
}
