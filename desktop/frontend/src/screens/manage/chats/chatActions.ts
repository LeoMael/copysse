// Qué se puede hacer con una conversación de este equipo (sin React).
import type { LocalChat } from "../../../bridge/chatTypes";
import type { Server } from "../../../bridge/serverTypes";
import type { Tool } from "../../../bridge/types";
import { usable } from "../../../lib/tools";

export type ChatAction = "show" | "continue" | "toServer" | "toFile" | "handoff" | "back" | "remove";
export type Act = (action: ChatAction, chat: LocalChat) => void;

/** A dónde se puede enviar lo de una herramienta (para varias a la vez, solo toServer y toFile). */
export interface SendOptions {
  toServer: boolean;
  toFile: boolean;
}

export function sendOptions(tool: string, tools: Tool[] | undefined, hasServer: boolean): SendOptions {
  const t = tools?.find((x) => x.id === tool);
  return { toServer: hasServer && !!t && usable(t, "hub"), toFile: !!t && usable(t, "export") };
}

/** Se le puede pasar el trabajo a tu servidor: libre y con una herramienta que sabe seguir allí. */
export function canHandoff(c: LocalChat, tools: Tool[] | undefined, server: Server | undefined): boolean {
  return server !== undefined && c.state === "idle" && c.cwd !== "" && !!tools?.some((t) => t.id === c.tool && usable(t, "handoff"));
}
