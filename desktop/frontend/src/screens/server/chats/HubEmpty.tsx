import { MessageSquareShare } from "lucide-react";
import { EmptyState } from "../../../components/EmptyState";
import { Button } from "../../../components/ui/button";
import { conversationsText, plural } from "../../../lib/format";
import type { HubTab } from "./HubChatTabs";

interface Props {
  tab: HubTab;
  /** Cuántas hay en la otra pestaña. */
  otherCount: number;
  onOther: () => void;
}

/** Una pestaña vacía: qué significa y, si en la otra hay algo, el botón para verla. */
export function HubEmpty({ tab, otherCount, onOther }: Props) {
  if (otherCount === 0) {
    return (
      <EmptyState icon={<MessageSquareShare />} title="Aún no hay conversaciones, ni aquí ni en el servidor.">
        Cuando chatees con esta cuenta, vuelve aquí para subirlas (o para traer las que suban los demás, en un grupo).
      </EmptyState>
    );
  }
  if (tab === "local") {
    return (
      <EmptyState icon={<MessageSquareShare />} title="Todo lo de esta cuenta está guardado allí."
        action={<Button onClick={onOther}>Ver lo guardado allí</Button>}>
        No queda ninguna conversación que solo esté en este equipo.
      </EmptyState>
    );
  }
  return (
    <EmptyState icon={<MessageSquareShare />} title="Aún no hay nada guardado allí."
      action={<Button onClick={onOther}>Ver las que solo están aquí</Button>}>
      {conversationsText(otherCount)} {plural(otherCount, "solo está", "solo están")} en este equipo: súbelas para tenerlas en el servidor.
    </EmptyState>
  );
}
