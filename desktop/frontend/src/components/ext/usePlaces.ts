import { useAllAccounts, useTools } from "../../hooks/queries";
import { accountLabel, accountOf, type AccountNamed } from "../../lib/accounts";
import { toolNameIn } from "../../lib/tools";

export interface Place { tool: string; account: string }

export interface Places {
  tool: (id: string) => string;
  /** La cuenta de este equipo donde está; null si es del equipo (sin cuenta). */
  who: (p: Place) => AccountNamed | null;
  /** Dónde está, en texto: «Claude Code (claude2 · mael@example.com)» o «Claude Code (del equipo)». */
  place: (p: Place) => string;
}

/** Cómo se dice dónde está una extensión. Para mostrarlo, PlaceName con `tool` y `who`. */
export function usePlaces(): Places {
  const tools = useTools().data;
  const accounts = useAllAccounts().data;
  const tool = (id: string) => toolNameIn(tools, id);
  const who = ({ tool: id, account }: Place) => (account ? accountOf(accounts, id, account) : null);
  const place = (p: Place) => {
    const a = who(p);
    return `${tool(p.tool)} (${a ? accountLabel(a) : "del equipo"})`;
  };
  return { tool, who, place };
}
