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
 * cuenta de su misma herramienta: ya lo ven todas (en Antigravity solo la principal: las añadidas están aisladas).
 */
export function useExtDest(from?: AccountRef): ExtDest {
  const tools = useTools().data ?? [];
  const accounts = useAllAccounts().data ?? [];
  const [picked, setPicked] = useState<AccountRef | null>(null);
  const sees = (r: AccountRef) => r.tool !== "agy" || accounts.some((a) => a.tool === r.tool && a.name === r.account && a.main);
  const here = (r: AccountRef, o: AccountRef) => (o.account === "" ? r.tool === o.tool && sees(r) : sameRef(r, o));
  const groups = groupAccounts(tools, accounts, "sessions").filter((g) => EXT_TOOLS.includes(g.tool.id))
    .map((g) => ({ ...g, options: g.options.filter((o) => !from || !here(o.ref, from)) }))
    .filter((g) => g.options.length > 0);
  return { groups, value: resolveChoice(groups, picked ?? { tool: from?.tool }), set: setPicked };
}
