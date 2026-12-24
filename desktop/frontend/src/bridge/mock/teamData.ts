// Datos de ejemplo de los grupos (puente simulado): el grupo «acme» en el VPS, al que ya te uniste, con
// conversaciones de otras personas, y «diseno», registrado pero sin unirte aún. Nunca hay secretos.
import type { HubChat, Server } from "../serverTypes";
import type { TeamEntry } from "../teamTypes";
import { chat } from "./serverData";

/** Quien sube desde este equipo (como compose.me en el backend). */
export const ME = "mael@fedora-pc";

const teamServer = (team: string): Server => ({ name: `vps-${team}`, target: `copysse-${team}@vps.example.com`, port: 0, identity: "", hubDir: "~/.copysse-hub",
  default: false, lastUsed: false, connection: "unknown", spaces: [team], team });

export const MOCK_TEAM_SERVERS: Server[] = [teamServer("acme"), teamServer("diseno")];

/** Los grupos que hay en el servidor simulado (para unirse): «otro» no existe. */
export const REMOTE_TEAMS = ["acme", "diseno"];

export function initialTeams(): TeamEntry[] {
  return [
    { team: "acme", server: "vps-acme", target: "copysse-acme@vps.example.com", joined: true, members: ["mael", "ana", "luis"], chats: 4,
      consent: true },
    { team: "diseno", server: "vps-diseno", target: "copysse-diseno@vps.example.com", joined: false, members: [], chats: 0, consent: false },
  ];
}

/** Lo que hay en el grupo «acme» frente a la cuenta «personal» de Claude Code (y la de Codex). */
export function initialTeamChats(): Record<string, HubChat[]> {
  return {
    acme: [
      chat("claude", "aa11bb22-0000-4000-8000-0000000000a1", "Diseñar la API de pagos", "api", "server_only", 1_100_000, "ana@portatil"),
      chat("claude", "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6", "Migrar el login a OAuth", "api", "local_newer", 2_450_000, ME),
      chat("claude", "1a2b3c4d-0000-4000-8000-000000000004", "Modo oscuro y variables CSS", "", "local_only", 96_000, ""),
      chat("claude", "1a2b3c4d-0000-4000-8000-000000000002", "Arreglar tests de pagos", "api", "up_to_date", 830_000, ME),
      chat("codex", "019a1b2c-3d4e-7f00-8000-0000000000b2", "Migración de la base de datos", "api", "server_newer", 420_000, "luis@sobremesa"),
    ],
  };
}
