import { useEffect, useState } from "react";
import type { TokenSetup } from "../../bridge/types";
import { Button } from "../../components/ui/button";
import type { Operation } from "../../hooks/useOperation";
import { AutoKey } from "./AutoKey";
import { BrowserNote } from "./BrowserNote";
import { ManualKey } from "./ManualKey";

interface Props {
  setup: TokenSetup;
  tool: string;
  account: string;
  /** Cómo se llama la cuenta para el usuario (correo o comando). */
  who: string;
  auto: Operation;
  manual: Operation;
}

/**
 * Crear la llave: primero el método automático (sin terminal); si falla con fallback o el usuario lo
 * prefiere, el manual. Pasar al manual con el automático en marcha lo cancela.
 */
export function KeyMethods({ setup, tool, account, who, auto, manual }: Props) {
  const [manualChosen, setManualChosen] = useState(false);
  const { phase, fallback, opId } = auto.state;
  const { cancel } = auto;
  const running = phase === "running" && opId !== null;
  useEffect(() => { if (manualChosen && running) cancel(); }, [manualChosen, running, cancel]);
  const showManual = manualChosen || (phase === "error" && fallback);
  const toAuto = () => { auto.reset(); setManualChosen(false); };
  return (
    <div className="flex flex-col gap-4">
      <BrowserNote />
      {showManual
        ? <ManualKey command={setup.command} tool={tool} account={account} why={!manualChosen} op={manual} />
        : <AutoKey command={setup.command} who={who} op={auto} onStart={() => void auto.run((b) => b.StartTokenSetup(tool, account))} />}
      <Button variant="link" size="sm" className="w-fit" onClick={showManual ? toAuto : () => setManualChosen(true)}>
        {showManual ? "Probar el método automático" : "Prefiero hacerlo a mano"}
      </Button>
    </div>
  );
}
