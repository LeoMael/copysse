import type { LocalChat } from "../../../bridge/chatTypes";
import { NEW_HANDOFF, type NavTarget } from "../../types";
import type { ChatAction } from "./chatActions";

/** La pantalla de cada acción, con la conversación ya elegida. */
export function goTo(action: Exclude<ChatAction, "show" | "continue" | "remove">, c: LocalChat): NavTarget {
  const from = { tool: c.tool, account: c.account, chats: [c.id] };
  switch (action) {
    case "toServer": return { screen: "send", what: "chats", via: "server", ...from };
    case "toFile": return { screen: "send", what: "chats", via: "file", ...from };
    case "handoff": return { screen: "server", tab: "sessions", handoff: NEW_HANDOFF, ...from };
    case "back": return { screen: "server", tab: "sessions", handoff: c.handoff?.id ?? NEW_HANDOFF };
  }
}
