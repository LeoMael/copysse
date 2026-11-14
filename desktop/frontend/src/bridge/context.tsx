import { createContext, useContext, useState, type ReactNode } from "react";
import { QueryCache } from "../lib/queryCache";
import type { Bridge } from "./api";

interface Ctx {
  bridge: Bridge;
  cache: QueryCache;
}

const BridgeContext = createContext<Ctx | null>(null);

/** El puente y su caché de lecturas (una por puente: los tests empiezan siempre en limpio). */
export function BridgeProvider({ bridge, children }: { bridge: Bridge; children: ReactNode }) {
  const [cache] = useState(() => new QueryCache());
  return <BridgeContext.Provider value={{ bridge, cache }}>{children}</BridgeContext.Provider>;
}

function useCtx(): Ctx {
  const c = useContext(BridgeContext);
  if (!c) throw new Error("useBridge fuera de BridgeProvider");
  return c;
}

export function useBridge(): Bridge {
  return useCtx().bridge;
}

export function useQueryCache(): QueryCache {
  return useCtx().cache;
}
