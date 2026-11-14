import { DropdownMenu as M } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "../../lib/cn";

export const DropdownMenu = M.Root;
export const DropdownMenuTrigger = M.Trigger;

export function DropdownMenuContent({ className, align = "end", ...props }: ComponentProps<typeof M.Content>) {
  return (
    <M.Portal>
      <M.Content align={align} sideOffset={4} className={cn(
        "z-50 min-w-48 overflow-hidden rounded-lg border border-border bg-surface p-1 shadow-md animate-in", className,
      )} {...props} />
    </M.Portal>
  );
}

export function DropdownMenuItem({ className, tone, ...props }: ComponentProps<typeof M.Item> & { tone?: "danger" }) {
  return (
    <M.Item className={cn(
      "flex cursor-default select-none items-center gap-2 rounded-md px-2 py-1.5 text-sm outline-none [&_svg]:size-4 [&_svg]:text-muted-foreground",
      "data-[highlighted]:bg-surface-muted data-[disabled]:pointer-events-none data-[disabled]:opacity-50",
      tone === "danger" && "text-danger [&_svg]:text-danger data-[highlighted]:bg-danger-soft",
      className,
    )} {...props} />
  );
}

export function DropdownMenuSeparator({ className, ...props }: ComponentProps<typeof M.Separator>) {
  return <M.Separator className={cn("-mx-1 my-1 h-px bg-border", className)} {...props} />;
}
