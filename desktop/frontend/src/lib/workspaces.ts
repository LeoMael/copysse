// Los workspaces en palabras. Sin React.
import type { Workspace } from "../bridge/workspaceTypes";
import { conversationsText, countText, formatSize } from "./format";

export type SpaceState = "open" | "locked" | "plain" | "downgraded";

export function spaceState(w: Workspace): SpaceState {
  if (w.downgraded) return "downgraded";
  if (!w.encrypted) return "plain";
  return w.open ? "open" : "locked";
}

/** Cuánto hay dentro: conversaciones y skills si se puede leer aquí; si no, solo lo que ocupa. */
export function spaceText(w: Workspace): string {
  const inside = w.chats !== undefined && w.skills !== undefined;
  const parts = inside ? [conversationsText(w.chats!), countText(w.skills!, "skill", "skills")] : [];
  if (w.accounts > 0) parts.push(countText(w.accounts, "cuenta", "cuentas"));
  parts.push(formatSize(w.size));
  if (!w.encrypted) parts.push("sin cifrar");
  return parts.join(" · ");
}
