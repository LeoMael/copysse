import { PanelRightOpen } from "lucide-react";
import { createContext, type ReactNode } from "react";
import { usePortalSlot } from "../../hooks/usePortalSlot";
import { useWide } from "../../hooks/useWide";
import { cn } from "../../lib/cn";

/** Dónde se abre el detalle (Detail): el hueco de la derecha o, sin sitio, null (un diálogo). */
export const DetailSlot = createContext<HTMLElement | null>(null);

/** Con cuánto ancho (rem) cabe el detalle al lado: ventanas de unos 1500 px. */
const SPLIT_FROM = 74;

// Llena el alto si la pantalla lo hace (fill); si no, se queda a la vista mientras la lista se desplaza.
const SLOT = "sticky top-4 flex h-[calc(100cqh-2rem)] w-[clamp(35rem,45%,76rem)] shrink-0 flex-col empty:hidden fill:static fill:h-auto";

/** Con mucho ancho el sitio del detalle está siempre: la lista no cambia de forma al abrir uno. */
function Nothing({ text }: { text: string }) {
  return (
    <div className="hidden w-[clamp(35rem,45%,76rem)] shrink-0 flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-input p-8 text-center text-muted-foreground
      @min-[160rem]/split:flex group-has-[[data-detail]:not(:empty)]/split:hidden">
      <PanelRightOpen className="size-6" aria-hidden="true" />
      <p className="text-[0.8125rem]">{text}</p>
    </div>
  );
}

/**
 * Una lista y, con sitio, a su derecha el detalle de lo que se elige (los visores usan Detail). Sin sitio, el detalle es
 * un diálogo y la lista ocupa todo. Pasa de una cosa a otra al redimensionar.
 */
export function SplitView({ empty, className, children }: { empty: string; className?: string; children: ReactNode }) {
  const { attach: measure, wide } = useWide(SPLIT_FROM);
  const { slot, attach } = usePortalSlot(SLOT, "data-detail");
  return (
    <DetailSlot value={wide ? slot : null}>
      <div ref={measure} data-split={wide} className="group/split @container/split flex min-w-0 items-stretch gap-5 fill:min-h-0 fill:flex-1">
        <div className={cn("@container/list flex min-w-0 flex-1 flex-col fill:min-h-0", className)}>{children}</div>
        <div ref={attach} className="contents" />
        {wide && <Nothing text={empty} />}
      </div>
    </DetailSlot>
  );
}
