import type { Bridge } from "./bridge/api";
import { BridgeProvider } from "./bridge/context";
import { ToastProvider } from "./components/toasts/ToastProvider";
import { App } from "./App";

export function Root({ bridge }: { bridge: Bridge }) {
  return (
    <BridgeProvider bridge={bridge}>
      <ToastProvider>
        <App />
      </ToastProvider>
    </BridgeProvider>
  );
}
