import { Button } from "../../components/ui/button";
import { ACTIONS } from "./accountActions";
import type { PrimaryKind } from "./accountView";

/** La acción visible de una cuenta: siempre con el mismo estilo (secundario), cambia solo qué hace. */
export function PrimaryAction({ kind, who, onClick }: { kind: PrimaryKind; who: string; onClick: () => void }) {
  const { icon: Icon, text, label } = ACTIONS[kind];
  return (
    <Button size="sm" variant="secondary" onClick={onClick} aria-label={label(who)}>
      <Icon aria-hidden="true" />{text}
    </Button>
  );
}
