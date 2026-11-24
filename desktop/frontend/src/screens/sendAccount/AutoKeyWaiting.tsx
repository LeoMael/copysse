import { useBridge } from "../../bridge/context";
import { InputPrompt } from "../../components/op/InputPrompt";
import { OpenLink } from "../../components/op/OpenLink";
import { Working } from "../../components/op/Working";
import type { Operation } from "../../hooks/useOperation";

/** El método automático en marcha: esperando al navegador, el enlace (sin abrirlo solo) y el código. */
export function AutoKeyWaiting({ who, op }: { who: string; op: Operation }) {
  const bridge = useBridge();
  const { state } = op;
  return (
    <div className="flex flex-col gap-3">
      {!state.input && <Working cancelling={state.cancelling} onCancel={op.cancel} label={`Esperando al navegador… autoriza el acceso con la cuenta ${who}.`} />}
      {state.openUrl && <OpenLink url={state.openUrl} onOpen={bridge.openURL} />}
      {state.input && <InputPrompt key={state.input.inputId} input={state.input} onSubmit={op.input} />}
    </div>
  );
}
