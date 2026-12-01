import { useState } from "react";
import { useAllAccounts, useTools } from "../../hooks/queries";
import { groupAccounts, resolveChoice, sameRef, type AccountGroup, type AccountRef } from "../../lib/accountChoice";
import { EXT_TOOLS } from "./extView";

export interface ExtDest {
  groups: AccountGroup[];
  value: AccountRef | null;
  set: (r: AccountRef) => void;
}

/**
 * A qué cuenta van: las de las herramientas con extensiones, menos la de origen. Lo del equipo (cuenta "") no se copia a otra
 * cuenta de su misma herramienta: ya lo ven todas.
 */
export function useExtDest(from?: AccountRef): ExtDest {
  const tools = useTools().data ?? [];
  const accounts = useAllAccounts().data ?? [];
  const [picked, setPicked] = useState<AccountRef | null>(null);
  const groups = groupAccounts(tools, accounts, "sessions").filter((g) => EXT_TOOLS.includes(g.tool.id))
    .map((g) => ({ ...g, options: g.options.filter((o) => !from || (from.account === "" ? o.ref.tool !== from.tool : !sameRef(o.ref, from))) }))
    .filter((g) => g.options.length > 0);
  return { groups, value: resolveChoice(groups, picked ?? { tool: from?.tool }), set: setPicked };
}
