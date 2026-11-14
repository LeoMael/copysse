// Escucha los eventos de UNA operación. Los eventos pueden llegar antes de que
// Start* devuelva el opId: se guardan y se reparten en cuanto se conoce.
import type { Bridge } from "../bridge/api";
import type { OpEvent } from "../bridge/types";

export class OpSubscription {
  private opId: string | null = null;
  private buffer: OpEvent[] = [];
  private off: (() => void) | null = null;
  private readonly bridge: Bridge;
  private readonly deliver: (ev: OpEvent) => void;

  constructor(bridge: Bridge, deliver: (ev: OpEvent) => void) {
    this.bridge = bridge;
    this.deliver = deliver;
  }

  listen(): void {
    this.stop();
    this.opId = null;
    this.buffer = [];
    this.off = this.bridge.onOpEvent((ev) => this.receive(ev));
  }

  bind(opId: string): void {
    this.opId = opId;
    const pending = this.buffer;
    this.buffer = [];
    pending.forEach((ev) => this.receive(ev));
  }

  stop(): void {
    this.off?.();
    this.off = null;
  }

  private receive(ev: OpEvent): void {
    if (!this.off) return;
    if (this.opId === null) {
      this.buffer.push(ev);
      return;
    }
    if (ev.payload.opId !== this.opId) return;
    this.deliver(ev);
    if (ev.type === "op:done" || ev.type === "op:error") this.stop();
  }
}
