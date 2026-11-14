import { Progress as P } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "../../lib/cn";

export function Progress({ value, className, indicatorClassName, ...props }: ComponentProps<typeof P.Root> & { indicatorClassName?: string }) {
  return (
    <P.Root value={value} className={cn("relative h-1.5 w-full overflow-hidden rounded-full bg-surface-muted", className)} {...props}>
      <P.Indicator className={cn("h-full bg-primary transition-[width] duration-200", indicatorClassName)} style={{ width: `${value ?? 0}%` }} />
    </P.Root>
  );
}
