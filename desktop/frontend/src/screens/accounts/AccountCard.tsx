import { AccountAvatar } from "./AccountAvatar";
import { AccountHelp } from "./AccountHelp";
import { AccountIdentity } from "./AccountIdentity";
import { AccountMenu } from "./AccountMenu";
import type { AccountViewProps } from "./AccountRow";
import { AccountStatusLine } from "./AccountStatusLine";
import { AccountUsageLine } from "./AccountUsageLine";
import { PrimaryAction } from "./PrimaryAction";
import { useAccountItem } from "./useAccountItem";

/**
 * Vista «Tarjetas»: lo mismo que la fila (identidad, estado, una acción visible y «…»), en una tarjeta.
 * Todas miden lo mismo en su fila de la rejilla y la acción va siempre abajo.
 */
export function AccountCard({ account: a, caps, handlers }: AccountViewProps) {
  const item = useAccountItem(a, caps, handlers);
  const { title, primary, help } = item;
  return (
    <li aria-label={title} className="flex h-full min-w-0 flex-col gap-3 rounded-lg border border-border bg-surface p-4 shadow-xs">
      <div className="flex items-start gap-3">
        <AccountAvatar account={a} />
        <div className="min-w-0 flex-1"><AccountIdentity account={a} title={title} /></div>
        <div className="-mr-1.5 -mt-1"><AccountMenu title={title} loggedIn={a.loggedIn} a={item.menu} /></div>
      </div>
      <AccountStatusLine status={item.status} helpId={help?.id} helpOpen={help?.open} onHelp={help?.toggle} />
      <AccountUsageLine tool={a.tool} name={a.name} />
      <AccountHelp help={help} />
      {primary && <div className="mt-auto flex border-t border-border pt-3"><PrimaryAction kind={primary.kind} who={title} onClick={primary.run} /></div>}
    </li>
  );
}
