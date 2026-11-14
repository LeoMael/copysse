import type { Line } from "../../bridge/types";
import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { Disclosure } from "../../components/ui/collapsible";

export function SendChatsDone({ out, count, result, onHome }: { out: string; count: number; result: Line[]; onHome: () => void }) {
  return (
    <SuccessPanel title={`${count === 1 ? "1 conversación lista" : `${count} conversaciones listas`} para llevar`} nextTitle="En el otro equipo"
      next={["Copia el archivo al otro equipo (USB, correo…).", "Abre copysse → Traer conversaciones.", "Suelta el archivo y pulsa Traer."]}
      actions={<Button variant="primary" onClick={onHome}>Volver al inicio</Button>}>
      <div className="flex flex-col gap-1">
        <p className="text-[13px] text-muted-foreground">Guardado en</p>
        <p className="break-all rounded-md border border-border bg-surface-muted px-3 py-2 font-mono text-[13px]">{out}</p>
      </div>
      <Disclosure label="Detalles"><LineList lines={result} /></Disclosure>
    </SuccessPanel>
  );
}
