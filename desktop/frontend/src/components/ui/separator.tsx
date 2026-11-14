import { Separator as Se } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "../../lib/cn";

export function Separator({ className, orientation = "horizontal", ...props }: ComponentProps<typeof Se.Root>) {
  return <Se.Root orientation={orientation} className={cn("shrink-0 bg-border", orientation === "horizontal" ? "h-px w-full" : "h-full w-px", className)} {...props} />;
}
