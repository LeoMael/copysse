import { ToolIcon } from "../../components/tool/ToolIcon";

/** De qué es una comprobación: la herramienta (o copysse) y, si la hay, la cuenta. */
export function CheckPlace({ tool, name, account }: { tool: string; name: string; account: string }) {
  return (
    <p className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
      <ToolIcon tool={tool} name={name} size="sm" />
      <span>{account ? `${name} · cuenta ${account}` : name}</span>
    </p>
  );
}
