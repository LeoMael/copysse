import { AccountUsageView } from "../../components/account/AccountUsageView";
import type { Account } from "../../bridge/types";
import { useAccountsUsage } from "../../hooks/queries";
import { accountLabel } from "../../lib/accounts";
import { findUsage } from "../../lib/usage";

/** Lo que le queda a la cuenta, dentro de su fila o su tarjeta de Gestión → Cuentas (comparte una sola lectura). */
export function AccountUsageLine({ account, className }: { account: Account; className?: string }) {
  const usage = findUsage(useAccountsUsage().data, account.tool, account.name);
  return <AccountUsageView usage={usage} who={accountLabel(account)} className={className} />;
}
