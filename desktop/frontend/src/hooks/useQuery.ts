import { useCallback, useEffect, useEffectEvent, useSyncExternalStore } from "react";
import { useQueryCache } from "../bridge/context";
import type { QueryState } from "../lib/queryCache";

export interface Query<T> {
  data: T | undefined;
  error: string | undefined;
  /** Aún no hay nada que enseñar (ni datos ni error): esqueleto. */
  loading: boolean;
  /** Hay una petición en curso, aunque se vean los datos anteriores. */
  fetching: boolean;
  /** Vuelve a pedirlo sin vaciar la vista. */
  reload: () => void;
}

const NONE: QueryState<never> = { data: undefined, error: undefined, fetching: false, updatedAt: 0 };
const noop = () => () => {};

/**
 * Lectura del puente con caché compartida. `key` identifica la petición ("accounts:claude"); con `null`
 * no se pide nada. Volver a una pantalla enseña lo guardado al instante y solo se vuelve a pedir si está
 * caducado (`staleMs`) o lo invalidó una operación.
 */
export function useQuery<T>(key: string | null, fetcher: () => Promise<T>, staleMs = 30_000): Query<T> {
  const cache = useQueryCache();
  const subscribe = useCallback((cb: () => void) => (key ? cache.subscribe(key, cb) : noop()), [cache, key]);
  const state = useSyncExternalStore(subscribe, () => (key ? cache.read<T>(key) : NONE));
  const fetchNow = useEffectEvent(() => key && cache.fetch(key, fetcher));

  useEffect(() => {
    if (key && cache.isStale(key, staleMs)) void fetchNow();
  }, [cache, key, staleMs]);

  const reload = useCallback(() => { if (key) cache.refresh(key, fetcher); }, [cache, key, fetcher]);
  return {
    data: state.data,
    error: state.error,
    loading: key !== null && state.data === undefined && state.error === undefined,
    fetching: state.fetching,
    reload,
  };
}
