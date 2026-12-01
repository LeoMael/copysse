import { useAllAccounts, useTools } from "../../hooks/queries";
import { accountLabel } from "../../lib/accounts";
import { toolNameIn } from "../../lib/tools";

interface Place { tool: string; account: string }

/** Cómo se dice dónde está una extensión: «Claude Code (mael@example.com)»; sin cuenta, es del equipo. */
export function usePlaces(): { tool: (id: string) => string; place: (p: Place) => string } {
  const tools = useTools().data;
  const accounts = useAllAccounts().data;
  const tool = (id: string) => toolNameIn(tools, id);
  const place = ({ tool: id, account }: Place) => {
    if (!account) return `${tool(id)} (del equipo)`;
    const a = accounts?.find((x) => x.tool === id && x.name === account);
    return `${tool(id)} (${a ? accountLabel(a) : account})`;
  };
  return { tool, place };
}
