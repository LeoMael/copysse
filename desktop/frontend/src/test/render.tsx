import { render } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";
import type { Bridge } from "../bridge/api";
import { BridgeProvider } from "../bridge/context";
import { createMockBridge } from "../bridge/mock";
import { ToastProvider } from "../components/toasts/ToastProvider";

export function renderWithBridge(ui: ReactElement, bridge: Bridge = createMockBridge({ delayMs: 0 })) {
  const user = userEvent.setup();
  const utils = render(
    <BridgeProvider bridge={bridge}>
      <ToastProvider>{ui}</ToastProvider>
    </BridgeProvider>,
  );
  return { ...utils, bridge, user };
}
