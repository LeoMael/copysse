import { act } from "@testing-library/react";

const observers = new Set<() => void>();

/** Un ResizeObserver que se dispara a mano (jsdom no mide): `vi.stubGlobal("ResizeObserver", FakeObserver)`. */
export class FakeObserver {
  private readonly run: () => void;
  constructor(cb: ResizeObserverCallback) { this.run = () => cb([], this as unknown as ResizeObserver); }
  observe() { observers.add(this.run); }
  unobserve() {}
  disconnect() { observers.delete(this.run); }
}

/** Avisa a todos del cambio de tamaño. */
export const fireResize = () => act(() => observers.forEach((run) => run()));
/** Cuántos siguen mirando. */
export const observing = () => observers.size;
export const resetObservers = () => observers.clear();
