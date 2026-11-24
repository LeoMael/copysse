import { MessagesSquare, SearchX } from "lucide-react";
import { EmptyState } from "../../components/EmptyState";
import { Button } from "../../components/ui/button";

interface Props {
  /** La cuenta tiene conversaciones, pero el proyecto o la búsqueda las ocultan todas. */
  filtered: boolean;
  query: string;
  toolName: string;
  onClear: () => void;
}

/** Lista vacía, con la explicación y lo que se puede hacer (según si es la cuenta o el filtro). */
export function NoConversations({ filtered, query, toolName, onClear }: Props) {
  if (filtered) {
    return (
      <EmptyState icon={<SearchX />} title={query.trim() ? `Ninguna conversación coincide con «${query.trim()}».` : "No hay conversaciones en este proyecto."}
        action={<Button onClick={onClear}>Ver todas</Button>}>
        Busca por parte del título o de la carpeta del proyecto.
      </EmptyState>
    );
  }
  return (
    <EmptyState icon={<MessagesSquare />} title="Esta cuenta aún no tiene conversaciones.">
      Cuando uses {toolName} con ella, aparecerán aquí. Si tus chats están en otra cuenta, elígela arriba.
    </EmptyState>
  );
}
