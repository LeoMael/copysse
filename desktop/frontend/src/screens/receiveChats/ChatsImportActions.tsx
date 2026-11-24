import { FlaskConical, MessagesSquare } from "lucide-react";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { conversationsText } from "../../lib/format";
import { missingFolder, type ImportForm } from "./importForm";

interface Props {
  form: ImportForm;
  count: number;
  disabled: boolean;
  onStart: () => void;
}

/** El botón que dice lo que hace («Traer 2 conversaciones» o «Simular») y qué falta o qué pasará. */
export function ChatsImportActions({ form, count, disabled, onStart }: Props) {
  const missing = missingFolder(form);
  const hint = missing ? "Elige la carpeta del proyecto en este equipo."
    : form.dryRun ? "Simulación: verás lo que haría, sin escribir nada."
    : "Antes verás lo que va a pasar y tendrás que confirmarlo.";
  return (
    <ActionBar hint={hint}>
      <Button variant="primary" onClick={onStart} disabled={disabled || missing}>
        {form.dryRun
          ? <><FlaskConical aria-hidden="true" /> Simular</>
          : <><MessagesSquare aria-hidden="true" /> Traer {conversationsText(count)}</>}
      </Button>
    </ActionBar>
  );
}
