import { ArrowDownToLine, ArrowUpFromLine } from "lucide-react";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { conversationsText } from "../../lib/format";

interface Props {
  pending: { push: number; pull: number };
  /** Con quién: «vps» o «el grupo acme». */
  where: string;
  busy: boolean;
  /** No se puede subir (un grupo sin tu consentimiento). */
  pushDisabled?: boolean;
  onPushAll: () => void;
  onPullAll: () => void;
}

function hint({ push, pull }: Props["pending"], where: string): string {
  if (push === 0 && pull === 0) return `Todo al día con ${where}.`;
  const parts = [push > 0 && `${conversationsText(push)} para subir`, pull > 0 && `${conversationsText(pull)} para traer`].filter(Boolean);
  return `${parts.join(" · ")}. Antes de nada verás qué se hace.`;
}

/** Subir o traer todo lo pendiente de una vez; cada botón dice cuántas. */
export function HubChatsActions({ pending, where, busy, pushDisabled = false, onPushAll, onPullAll }: Props) {
  return (
    <ActionBar hint={hint(pending, where)}>
      {pending.push > 0 && <Button disabled={busy || pushDisabled} onClick={onPushAll}><ArrowUpFromLine aria-hidden="true" /> Subir {pending.push}</Button>}
      {pending.pull > 0 && <Button variant="primary" disabled={busy} onClick={onPullAll}><ArrowDownToLine aria-hidden="true" /> Traer {pending.pull}</Button>}
    </ActionBar>
  );
}
