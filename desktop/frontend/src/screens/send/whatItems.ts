import { KeyRound, MessagesSquare, Puzzle, type LucideIcon } from "lucide-react";
import type { What } from "../types";

/** Lo que se lleva y se trae, en el mismo orden en Llevar y en Traer. */
export const WHAT_ITEMS: { id: What; label: string; icon: LucideIcon }[] = [
  { id: "chats", label: "Conversaciones", icon: MessagesSquare },
  { id: "skills", label: "Skills", icon: Puzzle },
  { id: "account", label: "Cuenta", icon: KeyRound },
];

export function whatLabel(what: What): string {
  return WHAT_ITEMS.find((i) => i.id === what)!.label;
}

/** Marca o desmarca una, siempre en el orden de la lista. */
export function toggleWhat(whats: What[], what: What): What[] {
  return WHAT_ITEMS.map((i) => i.id).filter((id) => (id === what ? !whats.includes(id) : whats.includes(id)));
}
