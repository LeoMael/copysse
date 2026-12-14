import type { Account } from "../../bridge/types";
import { AccountAvatar } from "./AccountAvatar";
import { AccountHelp } from "./AccountHelp";
import { AccountIdentity } from "./AccountIdentity";
import { AccountMenu } from "./AccountMenu";
import { AccountStatusLine } from "./AccountStatusLine";
import { AccountUsageLine } from "./AccountUsageLine";
import type { AccountCaps } from "./accountView";
import { PrimaryAction } from "./PrimaryAction";
import { useAccountItem, type AccountHandlers } from "./useAccountItem";

// Misma estructura en todas las filas. En un contenedor estrecho el estado va debajo del nombre; en uno
// ancho, en su propia columna, y la acción tiene ancho fijo para que el estado quede alineado entre filas.
const GRID =
  "grid items-center gap-x-3 gap-y-0.5 grid-cols-[auto_minmax(0,1fr)_auto_auto] " +
  "[grid-template-areas:'av_id_act_menu'_'av_st_act_menu'] " +
  // Muy estrecho (móvil): la acción, en su propia línea.
  "max-sm:grid-cols-[auto_minmax(0,1fr)_auto] max-sm:[grid-template-areas:'av_id_menu'_'av_st_menu'_'av_act_act'] " +
  "@3xl:grid-cols-[auto_minmax(0,1fr)_15rem_auto_auto] @3xl:[grid-template-areas:'av_id_st_act_menu']";

export interface AccountViewProps {
  account: Account;
  caps: AccountCaps;
  handlers: AccountHandlers;
}

/** Vista «Lista»: una fila por cuenta con identidad, estado, como mucho una acción a la vista y el resto en «…». */
export function AccountRow({ account: a, caps, handlers }: AccountViewProps) {
  const item = useAccountItem(a, caps, handlers);
  const { title, primary, help } = item;
  return (
    <li aria-label={title} className="px-4 py-3">
      <div className={GRID}>
        <div className="[grid-area:av]"><AccountAvatar account={a} /></div>
        <div className="min-w-0 [grid-area:id]"><AccountIdentity account={a} title={title} /></div>
        <div className="min-w-0 [grid-area:st]">
          <AccountStatusLine status={item.status} helpId={help?.id} helpOpen={help?.open} onHelp={help?.toggle} />
        </div>
        <div className="flex justify-end [grid-area:act] max-sm:mt-1.5 max-sm:justify-start @3xl:w-[13.5rem]">{primary && <PrimaryAction kind={primary.kind} who={title} onClick={primary.run} />}</div>
        <div className="[grid-area:menu]"><AccountMenu title={title} loggedIn={a.loggedIn} a={item.menu} /></div>
      </div>
      <AccountUsageLine tool={a.tool} name={a.name} className="ml-12 mt-2.5 max-w-xl" />
      <AccountHelp help={help} className="ml-12 mt-2.5" />
    </li>
  );
}
