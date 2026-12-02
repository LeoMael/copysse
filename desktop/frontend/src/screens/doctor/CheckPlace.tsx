import { AccountName } from "../../components/account/AccountName";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { useAllAccounts } from "../../hooks/queries";
import { accountOf } from "../../lib/accounts";

/** De qué es una comprobación: la herramienta (o copysse) y, si la hay, la cuenta (por su comando). */
export function CheckPlace({ tool, name, account }: { tool: string; name: string; account: string }) {
  const accounts = useAllAccounts().data;
  return (
    <p className="mt-1 flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
      <ToolIcon tool={tool} name={name} size="sm" />
      <span>{name}</span>
      {account && <><span aria-hidden="true">·</span><AccountName account={accountOf(accounts, tool, account)} /></>}
    </p>
  );
}
