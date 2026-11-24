import { Info, MoreHorizontal, Trash2 } from "lucide-react";
import { Button } from "../../components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "../../components/ui/dropdown-menu";
import { ACTIONS } from "./accountActions";
import type { PrimaryKind } from "./accountView";

/** Lo que se ofrece en el menú; null = no se ofrece (o ya está a la vista). */
export type MenuActions = Record<"use" | "login" | "check" | "send" | "receive" | "remove", (() => void) | null> & { details: () => void };

interface Props {
  title: string;
  a: MenuActions;
  /** La cuenta ya tiene sesión: «Iniciar sesión de nuevo». */
  loggedIn: boolean;
}

const ORDER: Exclude<PrimaryKind, "recopy">[] = ["use", "login", "check", "send", "receive"];

/** Lo demás que se puede hacer con una cuenta, en el menú «…» (lo visible no se repite aquí). */
export function AccountMenu({ title, a, loggedIn }: Props) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" aria-label={`Más acciones para ${title}`}><MoreHorizontal aria-hidden="true" /></Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        {ORDER.map((k) => {
          const run = a[k];
          const { icon: Icon, menuText } = ACTIONS[k];
          return run && <DropdownMenuItem key={k} onSelect={run}><Icon aria-hidden="true" />{k === "login" && loggedIn ? "Iniciar sesión de nuevo" : menuText}</DropdownMenuItem>;
        })}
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
