import { X } from "lucide-react";
import { useContext, useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { Dialog, DialogContent, DialogFooter, focusedNow } from "../ui/dialog";
import { DetailSlot } from "./SplitView";

interface Props {
  title: string;
  description?: ReactNode;
  icon?: ReactNode;
  children: ReactNode;
  /** El pie del diálogo, con su «Cerrar»; en el panel, solo `actions` (se cierra con la X o Escape). */
  footer: ReactNode;
  actions?: ReactNode;
  /** Ancho y alto del diálogo. */
  className?: string;
  onClose: () => void;
}

/** El detalle de algo: al lado de la lista si cabe (SplitView) y, si no, en un diálogo. Escape cierra los dos. */
export function Detail(props: Props) {
  const slot = useContext(DetailSlot);
  if (slot) return createPortal(<DetailPane {...props} />, slot);
  const { title, description, icon, children, footer, className, onClose } = props;
  return (
    <Dialog open>
      <DialogContent title={title} description={description} icon={icon} onEscape={onClose} closable className={className}>
        {children}
        <DialogFooter className="flex-wrap">{footer}</DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** No es modal: la lista sigue viva. Al abrirse recibe el foco y, al cerrarlo, vuelve a quien lo abrió. */
function DetailPane({ title, description, icon, children, actions, onClose }: Props) {
  const id = useId();
  const root = useRef<HTMLElement>(null);
  const [opener] = useState(focusedNow);
  useEffect(() => (root.current?.querySelector<HTMLElement>("[data-autofocus]") ?? root.current)?.focus({ preventScroll: true }), []);
  const close = () => {
    onClose();
    if (opener instanceof HTMLElement && opener.isConnected) opener.focus();
  };
  const onKeyDown = (e: KeyboardEvent) => {
    // Los menús y diálogos que cuelgan de aquí se cierran solos: Escape les llega a ellos.
    if (e.key === "Escape" && root.current?.contains(e.target as Node)) close();
  };
  return (
    <section ref={root} tabIndex={-1} aria-labelledby={id} onKeyDown={onKeyDown}
      className="flex min-h-0 flex-1 flex-col rounded-xl border border-border bg-surface shadow-sm outline-none">
      <header className="flex shrink-0 items-start gap-3 px-5 pt-4 pb-3">
        {icon && <div className="mt-0.5 shrink-0">{icon}</div>}
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <h2 id={id} className="text-base font-semibold leading-6 tracking-[-0.01em] [overflow-wrap:anywhere]">{title}</h2>
          {description && <p className="text-[0.8125rem] text-muted-foreground">{description}</p>}
        </div>
        <button type="button" onClick={close} aria-label="Cerrar"
          className="-mr-2 -mt-1 rounded-md p-1.5 text-muted-foreground hover:bg-surface-muted hover:text-foreground">
          <X className="size-4" aria-hidden="true" />
        </button>
      </header>
      <div className="relative flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-5 pb-4">{children}</div>
      {actions && <div className="flex shrink-0 flex-wrap items-center justify-end gap-2 rounded-b-xl border-t border-border bg-surface-muted/50 px-5 py-3">{actions}</div>}
    </section>
  );
}
