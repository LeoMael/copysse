import { CircleAlert, CircleCheck, Info, TriangleAlert, X } from "lucide-react";
import { Toast as T } from "radix-ui";
import type { ReactNode } from "react";
import type { LineKind } from "../../bridge/types";
import { cn } from "../../lib/cn";

export const ToastProviderRoot = T.Provider;

export function ToastViewport() {
  return <T.Viewport className="fixed bottom-4 right-4 z-[60] flex w-[360px] max-w-[calc(100vw-32px)] flex-col gap-2 outline-none" />;
}

const ICON: Record<LineKind, ReactNode> = {
  ok: <CircleCheck className="size-4 text-success" aria-hidden="true" />,
  info: <Info className="size-4 text-primary" aria-hidden="true" />,
  warn: <TriangleAlert className="size-4 text-warning" aria-hidden="true" />,
  danger: <CircleAlert className="size-4 text-danger" aria-hidden="true" />,
  error: <CircleAlert className="size-4 text-danger" aria-hidden="true" />,
};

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
      <span className="mt-0.5">{ICON[kind] ?? ICON.info}</span>
      <T.Description className="flex-1">{text}</T.Description>
      <T.Close aria-label="Cerrar aviso" className="rounded p-0.5 text-muted-foreground hover:bg-surface-muted hover:text-foreground">
        <X className="size-3.5" aria-hidden="true" />
      </T.Close>
    </T.Root>
  );
}
