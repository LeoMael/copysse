import { useEffect, useEffectEvent, useState } from "react";
import { useBridge, useQueryCache } from "../bridge/context";
import type { AccountUsage } from "../bridge/usageTypes";
import { LIVE_USAGE_DEFAULT, LIVE_USAGE_EVERY_MS, LIVE_USAGE_KEY, LIVE_USAGE_MODES, onAskAllLive, type LiveUsageMode } from "../lib/liveUsage";
import { useQuery, type Query } from "./useQuery";
import { useStoredChoice } from "./useStoredChoice";

/** La preferencia de Ajustes: preguntar al pulsar o solo. */
export function useLiveUsageMode(): [LiveUsageMode, (m: LiveUsageMode) => void] {
  return useStoredChoice(LIVE_USAGE_KEY, LIVE_USAGE_MODES, LIVE_USAGE_DEFAULT);
}

export interface LiveUsage extends Query<AccountUsage> {
  /** Ya se preguntó (o se pregunta solo): hay algo que enseñar o se está pidiendo. */
  asked: boolean;
  /** Pregunta ahora (la primera vez) o vuelve a preguntar. */
  ask: () => void;
}

/**
 * Lo que le queda a una cuenta que se pregunta en vivo (AccountUsageProbe). Su clave no está en MUTABLE_QUERIES: una
 * operación no la vuelve a pedir, para no preguntar a la herramienta sin que nadie lo diga. Lo preguntado se ve en todas
 * las pantallas mientras la app sigue abierta (solo en memoria).
 */
export function useLiveUsage(tool: string, name: string, mode: LiveUsageMode): LiveUsage {
  const bridge = useBridge();
  const cache = useQueryCache();
  const key = `liveUsage:${tool}:${name}`;
  const [clicked, setClicked] = useState(() => cache.read(key).updatedAt > 0);
  const asked = mode === "auto" || clicked;
  const q = useQuery(asked ? key : null, () => bridge.AccountUsageProbe(tool, name), mode === "auto" ? LIVE_USAGE_EVERY_MS : Infinity);
  const ask = () => (asked ? q.reload() : setClicked(true));
  // «Consultar todas» en Inicio.
  const onAskAll = useEffectEvent(() => { if (!q.fetching) ask(); });
  useEffect(() => onAskAllLive(onAskAll), []);
  return { ...q, asked, ask };
}
