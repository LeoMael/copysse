import { UsageMeters } from "../../components/account/UsageMeters";
import { useAccountsUsage } from "../../hooks/queries";
import { findUsage } from "../../lib/usage";

/** Lo que le queda a la cuenta, dentro de su fila o su tarjeta de Gestión → Cuentas (comparte una sola lectura). */
export function AccountUsageLine({ tool, name, className }: { tool: string; name: string; className?: string }) {
  const usage = findUsage(useAccountsUsage().data, tool, name);
  return <UsageMeters usage={usage} className={className} />;
}
