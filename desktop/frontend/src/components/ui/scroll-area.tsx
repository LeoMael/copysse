import { ScrollArea as SA } from "radix-ui";
import type { ComponentProps, Ref, UIEvent } from "react";
import { cn } from "../../lib/cn";

/** Zona desplazable con barra fina. `viewportRef` da acceso al elemento que se desplaza (p. ej., para virtualizar). */
export function ScrollArea({ className, children, viewportRef, onViewportScroll, ...props }: ComponentProps<typeof SA.Root> & {
  viewportRef?: Ref<HTMLDivElement>;
  onViewportScroll?: (e: UIEvent<HTMLDivElement>) => void;
}) {
  return (
    <SA.Root className={cn("relative overflow-hidden", className)} {...props}>
      <SA.Viewport ref={viewportRef} onScroll={onViewportScroll} className="size-full rounded-[inherit]">{children}</SA.Viewport>
      <SA.Scrollbar orientation="vertical" className="flex w-2.5 touch-none select-none p-0.5">
        <SA.Thumb className="relative flex-1 rounded-full bg-border hover:bg-input" />
      </SA.Scrollbar>
    </SA.Root>
  );
}
