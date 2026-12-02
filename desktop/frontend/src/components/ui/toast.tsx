import { X } from "lucide-react";
import { Toast as T } from "radix-ui";
import type { LineKind } from "../../bridge/types";
import { cn } from "../../lib/cn";
import { LevelIcon } from "../lines/LevelIcon";

export const ToastProviderRoot = T.Provider;

export function ToastViewport() {
  return <T.Viewport className="fixed bottom-4 right-4 z-[60] flex w-[22.5rem] max-w-[calc(100vw-2rem)] flex-col gap-2 outline-none" />;
}

interface Props {
  kind: LineKind;
  text: string;
  onClose: () => void;
}

/** Un aviso breve (Radix Toast: accesible, se cierra solo, se puede cerrar con la X). */
export function ToastItem({ kind, text, onClose }: Props) {
  return (
    <T.Root duration={5000} onOpenChange={(open) => !open && onClose()} className={cn(
      "flex items-start gap-2.5 rounded-lg border border-border bg-surface px-3.5 py-3 text-sm shadow-lg animate-in",
    )}>
      <LevelIcon kind={kind} decorative className={cn("mt-0.5", kind === "info" && "text-primary")} />
      <T.Description className="flex-1">{text}</T.Description>
      <T.Close aria-label="Cerrar aviso" className="rounded p-0.5 text-muted-foreground hover:bg-surface-muted hover:text-foreground">
        <X className="size-3.5" aria-hidden="true" />
      </T.Close>
    </T.Root>
  );
}
