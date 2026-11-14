import { useState } from "react";
import { useBridge } from "../bridge/context";
import type { Account, Caps, Tool } from "../bridge/types";
import { useLoad } from "./useLoad";

export interface ToolAccount {
  tools: Tool[];
  toolsError: string | undefined;
  tool: Tool | undefined;
  setTool: (id: string) => void;
  accounts: Account[];
  account: string;
  setAccount: (name: string) => void;
  reloadAccounts: () => void;
}

/** Una herramienta se puede elegir si está detectada y tiene la capacidad pedida. */
export function usable(t: Tool, cap: keyof Caps): boolean {
  return t.detected && t.caps[cap];
}

function defaultAccount(accounts: Account[], prefer: "active" | "main"): string {
  const first = prefer === "active" ? accounts.find((a) => a.active) : accounts.find((a) => a.main);
  return (first ?? accounts.find((a) => a.main) ?? accounts[0])?.name ?? "";
}

/** Selección de herramienta y cuenta, limitada a las herramientas con la capacidad `cap`. */
interface Initial {
  tool?: string;
  account?: string;
  /** Cuenta por defecto: la activa (por omisión) o la principal. */
  prefer?: "active" | "main";
}

export function useToolAccount(cap: keyof Caps, initial: Initial = {}): ToolAccount {
  const bridge = useBridge();
  const tools = useLoad(() => bridge.Tools(), "tools");
  const [toolSel, setTool] = useState(initial.tool ?? "");
  const list = tools.data ?? [];
  const tool = list.find((t) => t.id === toolSel && usable(t, cap)) ?? list.find((t) => usable(t, cap));
  const toolId = tool?.id ?? "";

  const accLoad = useLoad(
    () => (tool?.caps.accounts ? bridge.Accounts(toolId) : Promise.resolve([])),
    `accounts:${toolId}:${tool?.caps.accounts ?? false}`,
  );
  const accounts = accLoad.data ?? [];
  const [accSel, setAccSel] = useState<{ tool: string; name: string } | null>(
    initial.tool && initial.account ? { tool: initial.tool, name: initial.account } : null,
  );
  const picked = accSel?.tool === toolId && accounts.some((a) => a.name === accSel.name) ? accSel.name : null;

  return {
    tools: list,
    toolsError: tools.error,
    tool,
    setTool,
    accounts,
    account: picked ?? defaultAccount(accounts, initial.prefer ?? "active"),
    setAccount: (name) => setAccSel({ tool: toolId, name }),
    reloadAccounts: accLoad.reload,
  };
}
