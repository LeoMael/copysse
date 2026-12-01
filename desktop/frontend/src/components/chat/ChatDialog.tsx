import { useState, type ReactNode } from "react";
import { cn } from "../../lib/cn";
import { sessionTitle } from "../../lib/format";
import { Button } from "../ui/button";
import { Dialog, DialogContent, DialogFooter } from "../ui/dialog";

interface Props {
  title: string;
  description?: ReactNode;
  icon?: ReactNode;
  /** Los datos y el chat (Facts y ChatReader, o por qué no se puede leer). */
  children: ReactNode;
  /** Lo que se puede hacer con ella, en el pie. */
  actions?: ReactNode;
  /** Casi a toda la altura (para leer un chat); sin ello, lo que ocupe. */
  tall?: boolean;
  onClose: () => void;
}

/** La ventana de «Ver»: los datos de una conversación y su chat. Escape cierra. */
export function ChatDialog({ title, description, icon, children, actions, tall = true, onClose }: Props) {
  // Sin disparador de Radix, el foco no vuelve solo a donde estaba.
  const [opener] = useState(() => document.activeElement);
  const giveFocusBack = (e: Event) => {
    e.preventDefault();
    if (opener instanceof HTMLElement) opener.focus();
  };
  return (
    <Dialog open>
      <DialogContent title={sessionTitle(title)} description={description} icon={icon} onEscape={onClose} onCloseAutoFocus={giveFocusBack} closable
        className={cn("max-w-[920px] max-sm:w-[calc(100vw-16px)]", tall && "h-[calc(100vh-64px)]")}>
        {children}
        <DialogFooter className="flex-wrap">
          {actions}
          <Button onClick={onClose}>Cerrar</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
