import type { Bridge } from "./bridge/api";
import { BridgeProvider } from "./bridge/context";
import { ToastProvider } from "./components/toasts/ToastProvider";
import { TooltipProvider } from "./components/ui/tooltip";
import { App } from "./App";

export function Root({ bridge }: { bridge: Bridge }) {
  return (
    <BridgeProvider bridge={bridge}>
      <TooltipProvider delayDuration={400}>
        <ToastProvider>
          <App />
        </ToastProvider>
      </TooltipProvider>
    </BridgeProvider>
  );
}
