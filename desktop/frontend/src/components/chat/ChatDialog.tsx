import type { ReactNode } from "react";
import { cn } from "../../lib/cn";
import { sessionTitle } from "../../lib/format";
import { Detail } from "../shell/Detail";
import { Button } from "../ui/button";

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

/** «Ver»: los datos de una conversación y su chat, al lado de la lista si cabe o en un diálogo. Escape cierra. */
export function ChatDialog({ title, description, icon, children, actions, tall = true, onClose }: Props) {
  return (
    <Detail title={sessionTitle(title)} description={description} icon={icon} actions={actions} footer={<>{actions}<Button onClick={onClose}>Cerrar</Button></>}
      className={cn("max-w-[clamp(57.5rem,72vw,88rem)] max-sm:w-[calc(100vw-1rem)]", tall && "h-[calc(100vh-4rem)]")} onClose={onClose}>
      {children}
    </Detail>
  );
}
