import type { Account } from "../../bridge/types";
import { cn } from "../../lib/cn";
import { toolMeta } from "../../lib/tools";
import { avatarText } from "./accountView";

/** Avatar de una cuenta: su letra (ver avatarText) sobre el color de su herramienta. Decorativo. */
export function AccountAvatar({ account: a, size = "md" }: { account: Pick<Account, "tool" | "name" | "email" | "command">; size?: "sm" | "md" }) {
  return (
    <span aria-hidden="true" data-tool-tone={toolMeta(a.tool).tone}
      className={cn("flex shrink-0 select-none items-center justify-center rounded-full bg-tool-soft font-semibold text-tool-fg ring-1 ring-inset ring-tool/25",
        size === "md" ? "size-9 text-[0.8125rem]" : "size-7 text-[0.71875rem]")}>
      {avatarText(a)}
    </span>
  );
}
