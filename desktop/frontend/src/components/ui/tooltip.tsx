import { Tooltip as T } from "radix-ui";
import type { ReactNode } from "react";

export const TooltipProvider = T.Provider;

export function Tooltip({ content, children, side = "top" }: { content: ReactNode; children: ReactNode; side?: "top" | "right" | "bottom" | "left" }) {
  // Con su propio Provider (como shadcn/ui): funciona también fuera de la raíz de la app (tests, portales).
  return (
    <T.Provider delayDuration={400}>
    <T.Root>
      <T.Trigger asChild>{children}</T.Trigger>
      <T.Portal>
        <T.Content side={side} sideOffset={6} className="z-50 max-w-64 rounded-md bg-foreground px-2.5 py-1.5 text-xs text-background shadow-md animate-in">
          {content}
        </T.Content>
      </T.Portal>
    </T.Root>
    </T.Provider>
  );
}
