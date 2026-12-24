// Elige la implementación del puente: simulado con `--mode mock` o VITE_MOCK=1; si no, Wails.
// La condición usa import.meta.env directamente para que Vite la resuelva al compilar
// y el simulado no entre en el paquete de producción.
import type { Bridge } from "./api";

interface Env {
  MODE: string;
  VITE_MOCK?: string;
}

/** La condición de createBridge, para los tests (allí va escrita entera para que Vite la resuelva). */
export function isMockMode(env: Env): boolean {
  return env.MODE === "mock" || env.VITE_MOCK === "1" || env.VITE_MOCK === "true";
}

export async function createBridge(): Promise<Bridge> {
  if (import.meta.env.MODE === "mock" || import.meta.env.VITE_MOCK === "1" || import.meta.env.VITE_MOCK === "true") {
    const { createMockBridge } = await import("./mock");
    return createMockBridge({ manySpaces: true });
  }
  const { createWailsBridge } = await import("./wails");
  return createWailsBridge();
}
