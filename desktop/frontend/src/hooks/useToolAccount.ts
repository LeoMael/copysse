import { useState } from "react";
import type { Account, Caps, Tool } from "../bridge/types";
import { useAccounts, useTools } from "./queries";

export interface ToolAccount {
  tools: Tool[];
  toolsError: string | undefined;
  /** La herramienta elegida arriba, si tiene la capacidad pedida. */
  tool: Tool | undefined;
  /** La herramienta elegida arriba, la tenga o no (para decir «X no lo permite»). */
  selected: Tool | undefined;
  /** Aún no se sabe qué herramientas hay. */
  loading: boolean;
  accounts: Account[];
  accountsLoading: boolean;
  account: string;
  setAccount: (name: string) => void;
}

/** Una herramienta se puede elegir si está detectada y tiene la capacidad pedida. */
export function usable(t: Tool, cap: keyof Caps): boolean {
  return t.detected && t.caps[cap];
}

/** La herramienta con ese id (detectada) o, con "", la primera detectada. */
export function resolveTool(tools: Tool[], id: string): Tool | undefined {
  const detected = tools.filter((t) => t.detected);
  return detected.find((t) => t.id === id) ?? (id ? tools.find((t) => t.id === id) : detected[0]);
}

function defaultAccount(accounts: Account[], prefer: "active" | "main"): string {
  const first = prefer === "active" ? accounts.find((a) => a.active) : accounts.find((a) => a.main);
  return (first ?? accounts.find((a) => a.main) ?? accounts[0])?.name ?? "";
}

interface Initial {
  /** La herramienta elegida en la barra superior ("" = la primera detectada). */
  tool?: string;
  account?: string;
  /** Cuenta por defecto: la activa (por omisión) o la principal. */
  prefer?: "active" | "main";
}

/** Herramienta (la de la barra superior) y cuenta, limitadas a lo que permite la capacidad `cap`. */
export function useToolAccount(cap: keyof Caps, initial: Initial = {}): ToolAccount {
  const tools = useTools();
  const list = tools.data ?? [];
  const selected = resolveTool(list, initial.tool ?? "");
  const tool = selected && usable(selected, cap) ? selected : undefined;
  const toolId = tool?.id ?? "";
  const acc = useAccounts(toolId, tool?.caps.accounts ?? false);
  const accounts = acc.data ?? [];
  const [accSel, setAccSel] = useState<{ tool: string; name: string } | null>(
    initial.account ? { tool: initial.tool ?? "", name: initial.account } : null,
  );
  const picked = accSel && (!accSel.tool || accSel.tool === toolId) && accounts.some((a) => a.name === accSel.name) ? accSel.name : null;
  return {
    tools: list,
    toolsError: tools.error,
    tool,
    selected,
    loading: tools.loading,
    accounts,
    accountsLoading: acc.loading,
    account: picked ?? defaultAccount(accounts, initial.prefer ?? "active"),
    setAccount: (name) => setAccSel({ tool: toolId, name }),
  };
}
