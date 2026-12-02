import type { AccountNamed } from "../../lib/accounts";
import { AccountName } from "../account/AccountName";

/** Dónde está una extensión: la herramienta y su cuenta (AccountName) o «del equipo». El texto, usePlaces().place. */
export function PlaceName({ tool, who, className }: { tool: string; who: AccountNamed | null; className?: string }) {
  return (
    <span className={className}>
      {tool} {who ? <AccountName account={who} className="whitespace-normal" /> : "(del equipo)"}
    </span>
  );
}
