import { X } from "lucide-react";
import { Dialog as D } from "radix-ui";
import { createContext, useContext, useState, type ComponentProps, type KeyboardEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { usePortalSlot } from "../../hooks/usePortalSlot";
import { cn } from "../../lib/cn";

export const Dialog = D.Root;

/** Lleva el foco al elemento marcado con data-autofocus (p. ej., «No» en una pregunta), si lo hay. */
function focusMarked(e: Event) {
  const root = e.currentTarget as HTMLElement | null;
  const target = root?.querySelector<HTMLElement>("[data-autofocus]");
  if (target) {
    e.preventDefault();
    target.focus();
  }
}

/** Dónde pinta DialogFooter sus acciones: fuera del cuerpo que se desplaza. */
const FooterSlot = createContext<HTMLElement | null>(null);

interface ContentProps extends Omit<ComponentProps<typeof D.Content>, "title"> {
  title: ReactNode;
  description?: ReactNode;
  icon?: ReactNode;
  /** Lo que hace Escape. Nunca confirma nada. */
  onEscape: () => void;
  /** Enter no activa ningún botón (preguntas de confirmación y elecciones). */
  blockEnter?: boolean;
  /** Muestra la X de cerrar (llama a onEscape). */
  closable?: boolean;
  size?: "md" | "lg";
}

/** Lo que tenía el foco; si era una opción de un menú (que se cierra), el botón que abre ese menú. */
export function focusedNow(): Element | null {
  const now = document.activeElement;
  const trigger = now?.closest('[role="menu"]')?.getAttribute("aria-labelledby");
  return (trigger && document.getElementById(trigger)) || now;
}

/**
 * Los diálogos se abren con estado, sin disparador de Radix: sin esto, al cerrarlos el foco se perdería.
 * Se usa dentro de D.Portal, que solo monta su contenido al abrir: lo enfocado entonces es quien lo abrió.
 */
function useFocusBack() {
  const [opener] = useState(focusedNow);
  return (e: Event) => {
    e.preventDefault();
    if (opener instanceof HTMLElement && opener.isConnected) opener.focus();
  };
}

/**
 * Diálogo modal: cabecera fija, cuerpo que se desplaza y pie fijo. El pie (DialogFooter) puede declararse
 * en cualquier parte del cuerpo (una pregunta, un resultado…): siempre se pinta abajo, a la vista.
 */
export function DialogContent(props: ContentProps) {
  return (
    <D.Portal>
      <D.Overlay className="fixed inset-0 z-50 bg-overlay backdrop-blur-[2px] animate-in" />
      <DialogBox {...props} />
    </D.Portal>
  );
}

function DialogBox({ title, description, icon, onEscape, blockEnter, closable, size = "md", className, children, ...props }: ContentProps) {
  // El pie está en el DOM ya en el primer render: Radix encuentra su data-autofocus («No», «Cerrar»…).
  const { slot, attach } = usePortalSlot("shrink-0 empty:hidden", "data-dialog-footer");
  const giveFocusBack = useFocusBack();
  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === "Enter" && blockEnter) e.preventDefault();
  };
  return (
    <D.Content
      aria-describedby={undefined}
      aria-modal="true"
      onOpenAutoFocus={focusMarked}
      onCloseAutoFocus={giveFocusBack}
      onEscapeKeyDown={(e) => { e.preventDefault(); onEscape(); }}
      onPointerDownOutside={(e) => e.preventDefault()}
      onInteractOutside={(e) => e.preventDefault()}
      onKeyDown={onKeyDown}
      className={cn(
        "fixed left-1/2 top-1/2 z-50 flex max-h-[calc(100vh-4rem)] w-[calc(100vw-3rem)] -translate-x-1/2 -translate-y-1/2 flex-col",
        "rounded-xl border border-border bg-surface shadow-lg outline-none animate-pop",
        size === "md" ? "max-w-[clamp(32.5rem,28vw,42rem)]" : "max-w-[clamp(40rem,36vw,54rem)]",
        className,
      )}
      {...props}
    >
      <DialogHeader title={title} description={description} icon={icon} onClose={closable ? onEscape : undefined} />
      <FooterSlot.Provider value={slot}>
        {/* relative: los inputs ocultos de Radix (radio, select) se posicionan aquí y no desplazan nada fuera. */}
        <div data-dialog-body="" className="relative flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-6 pb-5">{children}</div>
      </FooterSlot.Provider>
      <div ref={attach} className="contents" />
    </D.Content>
  );
}

function DialogHeader({ title, description, icon, onClose }: { title: ReactNode; description?: ReactNode; icon?: ReactNode; onClose?: () => void }) {
  return (
    <div className="flex shrink-0 items-start gap-3 px-6 pt-5 pb-3">
      {icon && <div className="mt-0.5 shrink-0">{icon}</div>}
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <D.Title className="text-base font-semibold leading-6 tracking-[-0.01em]">{title}</D.Title>
        {description && <p className="text-[0.8125rem] text-muted-foreground">{description}</p>}
      </div>
      {onClose && (
        <button type="button" onClick={onClose} aria-label="Cerrar"
          className="-mr-2 -mt-1 rounded-md p-1.5 text-muted-foreground hover:bg-surface-muted hover:text-foreground">
          <X className="size-4" aria-hidden="true" />
        </button>
      )}
    </div>
  );
}

/** Pie de un diálogo: acciones alineadas a la derecha, fijas abajo aunque el cuerpo se desplace. */
export function DialogFooter({ className, ...props }: ComponentProps<"div">) {
  const slot = useContext(FooterSlot);
  const footer = <div className={cn("flex items-center justify-end gap-2 rounded-b-xl border-t border-border bg-surface-muted/50 px-6 py-3", className)} {...props} />;
  return slot ? createPortal(footer, slot) : footer;
}
