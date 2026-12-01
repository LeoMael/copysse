import { useMemo, useState } from "react";
import type { Account, Caps, Tool } from "../bridge/types";
import { findOption, groupAccounts, resolveChoice, type AccountGroup, type AccountRef } from "../lib/accountChoice";
import { useAllAccounts, useTools } from "./queries";

export interface AccountChoice {
  /** Cuentas de las herramientas detectadas que pueden hacer lo pedido, por herramienta. */
  groups: AccountGroup[];
  /** La cuenta elegida (o la de por defecto); null si ninguna herramienta lo permite. */
  value: AccountRef | null;
  set: (ref: AccountRef) => void;
  /** La herramienta de la cuenta elegida. */
  tool: Tool | undefined;
  /** Nombre de la cuenta elegida ("" = la principal). */
  account: string;
  /** La cuenta elegida tal como la da el backend (no la hay si la herramienta no enumera cuentas). */
  selected: Account | undefined;
  /** Aún no se sabe qué herramientas y cuentas hay: esqueleto. */
  loading: boolean;
  error: string | undefined;
}

/**
 * Qué cuenta se usa en una pantalla. La herramienta no se elige aparte: es la de la cuenta. Por omisión,
 * la que llega al navegar (`initial`, p. ej. desde una fila de Gestión → Cuentas) o la principal de la
 * primera herramienta detectada que puede hacer `cap`.
 */
export function useAccountChoice(cap: keyof Caps, initial: Partial<AccountRef> = {}): AccountChoice {
  const tools = useTools();
  const accounts = useAllAccounts();
  const groups = useMemo(() => groupAccounts(tools.data ?? [], accounts.data ?? [], cap), [tools.data, accounts.data, cap]);
  const [picked, setPicked] = useState<AccountRef | null>(null);
  const value = resolveChoice(groups, picked ?? initial);
  const option = findOption(groups, value);
  return {
    groups,
    value,
    set: setPicked,
    tool: groups.find((g) => g.tool.id === value?.tool)?.tool,
    account: value?.account ?? "",
    selected: option?.account,
    loading: tools.loading || accounts.loading,
    error: tools.error,
  };
}
