import { cn } from "../../lib/cn";
import type { AccountItem } from "./useAccountItem";

/** El panel de «¿Qué hago?» de una cuenta (plegado hasta que se pulsa). */
export function AccountHelp({ help, className }: { help: AccountItem["help"]; className?: string }) {
  if (!help) return null;
  return (
    <p id={help.id} hidden={!help.open} className={cn("rounded-md bg-surface-muted px-3 py-2 text-[0.8125rem] leading-5 text-muted-foreground", className)}>
      {help.text}
    </p>
  );
}
