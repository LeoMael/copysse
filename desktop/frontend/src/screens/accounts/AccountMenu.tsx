import { ArrowDownToLine, CircleUserRound, Info, KeyRound, LogIn, MoreHorizontal, ShieldCheck, Trash2 } from "lucide-react";
import { Button } from "../../components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "../../components/ui/dropdown-menu";

/** Lo que se puede hacer con una cuenta; null = no se ofrece (o ya está a la vista). */
export interface AccountActions {
  login: (() => void) | null;
  use: (() => void) | null;
  liveCheck: (() => void) | null;
  send: () => void;
  receive: (() => void) | null;
  details: () => void;
  remove: (() => void) | null;
}

/** Acciones secundarias de la tarjeta, en el menú «…». */
export function AccountMenu({ title, a }: { title: string; a: AccountActions }) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" aria-label={`Más acciones para ${title}`}><MoreHorizontal aria-hidden="true" /></Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        {a.use && <DropdownMenuItem onSelect={a.use}><CircleUserRound aria-hidden="true" />Usar por defecto</DropdownMenuItem>}
        {a.login && <DropdownMenuItem onSelect={a.login}><LogIn aria-hidden="true" />Iniciar sesión de nuevo</DropdownMenuItem>}
        {a.liveCheck && <DropdownMenuItem onSelect={a.liveCheck}><ShieldCheck aria-hidden="true" />Comprobar de verdad</DropdownMenuItem>}
        <DropdownMenuItem onSelect={a.send}><KeyRound aria-hidden="true" />Llevar a otro equipo</DropdownMenuItem>
        {a.receive && <DropdownMenuItem onSelect={a.receive}><ArrowDownToLine aria-hidden="true" />Traer de un archivo</DropdownMenuItem>}
        <DropdownMenuItem onSelect={a.details}><Info aria-hidden="true" />Detalles</DropdownMenuItem>
        {a.remove && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem tone="danger" onSelect={a.remove}><Trash2 aria-hidden="true" />Quitar…</DropdownMenuItem>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
