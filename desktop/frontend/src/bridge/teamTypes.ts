// Tipos de los grupos (DESKTOP_BRIDGE.md, «Ampliación: servidor propio, fase 2»). Mismo nombre en Go y en TS.
// Ninguno lleva secretos: la frase del grupo va como argumento suelto de StartTeamInit y StartTeamJoin.
import type { HubChat } from "./serverTypes";
import type { Line } from "./types";

/** Un grupo de los servidores de grupo registrados aquí (team ls). */
export interface TeamEntry {
  team: string;
  /** El servidor del grupo en este equipo. */
  server: string;
  /** copysse-<grupo>@equipo ("" si no se sabe). */
  target: string;
  /** Este equipo tiene la llave del grupo. */
  joined: boolean;
  /** Nombres declarados en el grupo (no son una firma). */
  members: string[];
  chats: number;
  /** El consentimiento de este equipo para compartir con el grupo: sin él no se puede subir. */
  consent: boolean;
}

export interface TeamInitReq {
  team: string;
  /** Tu nombre en el grupo ("" = tu usuario de este equipo). */
  name: string;
  /** administrador@equipo: antes prepara el usuario del grupo en el servidor. "" = ya está registrado aquí. */
  admin: string;
  /** Con admin, cómo se llamará aquí ("" = <equipo>-<grupo>); sin él, el servidor del grupo ("" = el único). */
  server: string;
}

export interface TeamJoinReq {
  team: string;
  name: string;
  /** El equipo del servidor (sin usuario): antes registra copysse-<grupo>@host. "" = ya está aquí. */
  host: string;
  /** Con host, cómo se llamará aquí (obligatorio); sin él, el servidor del grupo ("" = el único). */
  server: string;
}

/** Una conversación de la vista previa de una subida; en un grupo, ya tapada si llevaba un posible secreto. */
export interface PreviewChat extends HubChat {
  /** RFC3339 ("" fuera de un grupo). */
  modified: string;
  /** El primer mensaje, recortado. */
  firstPrompt: string;
  /** «3 llave de AWS (AKIA), 1 lectura de un .env»: solo el tipo y el recuento, nunca el valor. "" = ninguno. */
  secrets: string;
  secretLines: number;
}

/** Lo que subiría StartPush, sin subir nada (push --dry-run). */
export interface PushPreview {
  server: string;
  /** "" = tu espacio personal. */
  team: string;
  chats: PreviewChat[];
  /** Más nuevas en el servidor: no se suben. */
  behind: number;
  unchanged: number;
  withMemory: boolean;
  /** Lo que verá el grupo y los posibles secretos (danger); las herramientas experimentales (warn). */
  warnings: Line[];
}
