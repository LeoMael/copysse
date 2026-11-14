import type { OpEvent } from "../types";

type Handler = (ev: OpEvent) => void;

/** Emisor mínimo de eventos de operación (imita runtime.EventsOn). */
export class OpEmitter {
  private handlers = new Set<Handler>();

  on(handler: Handler): () => void {
    this.handlers.add(handler);
    return () => this.handlers.delete(handler);
  }

  emit(ev: OpEvent): void {
    for (const h of [...this.handlers]) h(ev);
  }
}
