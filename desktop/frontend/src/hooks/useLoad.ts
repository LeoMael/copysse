import { useCallback, useEffect, useEffectEvent, useState } from "react";
import { errorMessage } from "../bridge/errors";

interface Result<T> {
  key: string;
  run: string;
  data?: T;
  error?: string;
}

export interface Loaded<T> {
  data: T | undefined;
  error: string | undefined;
  loading: boolean;
  reload: () => void;
}

/**
 * Carga datos del puente. `key` identifica la petición (cambia → se vuelve a pedir y los
 * datos anteriores dejan de valer); `reload` repite la misma petición sin vaciar la vista.
 */
export function useLoad<T>(load: () => Promise<T>, key: string): Loaded<T> {
  const [result, setResult] = useState<Result<T> | null>(null);
  const [nonce, setNonce] = useState(0);
  const run = `${key}#${nonce}`;
  const fetchNow = useEffectEvent(() => load());

  useEffect(() => {
    let alive = true;
    fetchNow().then(
      (data) => alive && setResult({ key, run, data }),
      (e: unknown) => alive && setResult({ key, run, error: errorMessage(e) }),
    );
    return () => {
      alive = false;
    };
  }, [key, run]);

  const reload = useCallback(() => setNonce((n) => n + 1), []);
  const current = result?.key === key ? result : null;
  return { data: current?.data, error: current?.error, loading: result?.run !== run, reload };
}
