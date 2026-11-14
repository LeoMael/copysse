import { vi } from "vitest";
import type { Bridge } from "../bridge/api";
import { createMockBridge } from "../bridge/mock";
import type { OpEvent } from "../bridge/types";

/** Puente controlado a mano: los eventos los emite el test. */
export function createFakeBridge() {
  const base = createMockBridge({ delayMs: 0 });
  const handlers = new Set<(ev: OpEvent) => void>();
  const bridge: Bridge = {
    ...base,
    onOpEvent: (h) => {
      handlers.add(h);
      return () => handlers.delete(h);
    },
    StartExport: vi.fn(async () => "op-1"),
    Answer: vi.fn(async () => {}),
    Choose: vi.fn(async () => {}),
    Cancel: vi.fn(async () => {}),
    Input: vi.fn(async () => {}),
    openURL: vi.fn(),
  };
  const emit = (ev: OpEvent) => handlers.forEach((h) => h(ev));
  return { bridge, emit, listeners: () => handlers.size };
}
