// Caché pequeña de lecturas del puente: stale-while-revalidate, sin dependencias.
// - Cada clave guarda el último dato (o error) y cuándo llegó.
// - Al montar una vista se enseña lo que haya y, si está caducado, se vuelve a pedir en segundo plano.
// - `invalidate(prefijos)` marca como caducadas las claves que empiezan así y vuelve a pedir las que se ven.
// Nunca guarda secretos: solo respuestas de métodos de lectura (Tools, Accounts, Sessions…).
import { errorMessage } from "../bridge/errors";

export interface QueryState<T> {
  data: T | undefined;
  error: string | undefined;
  /** Hay una petición en curso (con o sin datos anteriores). */
  fetching: boolean;
  updatedAt: number;
}

interface Entry {
  state: QueryState<unknown>;
  stale: boolean;
  inflight: Promise<void> | null;
  fetcher: (() => Promise<unknown>) | null;
  listeners: Set<() => void>;
}

const EMPTY: QueryState<never> = { data: undefined, error: undefined, fetching: false, updatedAt: 0 };

export class QueryCache {
  private entries = new Map<string, Entry>();
  private readonly now: () => number;

  constructor(now: () => number = () => Date.now()) {
    this.now = now;
  }

  private entry(key: string): Entry {
    let e = this.entries.get(key);
    if (!e) {
      e = { state: EMPTY, stale: true, inflight: null, fetcher: null, listeners: new Set() };
      this.entries.set(key, e);
    }
    return e;
  }

  private set(e: Entry, patch: Partial<QueryState<unknown>>) {
    e.state = { ...e.state, ...patch };
    e.listeners.forEach((l) => l());
  }

  read<T>(key: string): QueryState<T> {
    return (this.entries.get(key)?.state ?? EMPTY) as QueryState<T>;
  }

  subscribe(key: string, listener: () => void): () => void {
    const e = this.entry(key);
    e.listeners.add(listener);
    return () => e.listeners.delete(listener);
  }

  /** ¿Hay que volver a pedirlo? Sin datos, invalidado o más viejo que `staleMs`. */
  isStale(key: string, staleMs: number): boolean {
    const e = this.entries.get(key);
    if (!e || e.stale || e.state.updatedAt === 0) return true;
    return this.now() - e.state.updatedAt > staleMs;
  }

  /** Pide el dato (una sola petición a la vez por clave). Los datos anteriores siguen a la vista. */
  fetch<T>(key: string, fetcher: () => Promise<T>): Promise<void> {
    const e = this.entry(key);
    e.fetcher = fetcher;
    if (e.inflight) return e.inflight;
    e.stale = false;
    this.set(e, { fetching: true });
    const run = fetcher().then(
      (data) => this.set(e, { data, error: undefined, fetching: false, updatedAt: this.now() }),
      (err: unknown) => this.set(e, { error: errorMessage(err), fetching: false, updatedAt: this.now() }),
    ).finally(() => {
      e.inflight = null;
      if (e.stale && e.fetcher && e.listeners.size > 0) void this.fetch(key, e.fetcher);
    });
    e.inflight = run;
    return run;
  }

  /** Vuelve a pedirlo aunque esté fresco (si ya hay una petición en curso, se repite al terminar). */
  refresh<T>(key: string, fetcher: () => Promise<T>): void {
    const e = this.entry(key);
    e.fetcher = fetcher;
    e.stale = true;
    if (!e.inflight) void this.fetch(key, fetcher);
  }

  /** Marca como caducadas las claves con esos prefijos; las que alguien está viendo se piden ya. */
  invalidate(prefixes: readonly string[]): void {
    for (const [key, e] of this.entries) {
      if (!prefixes.some((p) => key === p || key.startsWith(`${p}:`))) continue;
      e.stale = true;
      if (e.listeners.size > 0 && e.fetcher && !e.inflight) void this.fetch(key, e.fetcher);
    }
  }
}

/**
 * Lo que puede cambiar una operación larga (cuentas, credenciales, sesiones, comprobaciones…). Se invalida
 * al terminar cualquier operación: es barato (stale-while-revalidate) y nunca deja datos viejos.
 */
export const MUTABLE_QUERIES = ["accounts", "sessions", "tokenSetup", "checks", "setupPlan", "authStatus", "authPath", "exportPath",
  "servers", "serverChecks", "hubList", "deliveries", "teams", "pushPreview", "sshKey", "handoffs", "handoffPlan", "serverContent", "chatVersions",
  "chats", "chatInfo", "chatPage", "chatTrash", "extList", "extMatrix", "extDetail", "extTrash", "extFavorites", "remoteExts", "remoteExt",
  "serverSessions", "serverStatus", "serverChat", "device"] as const;
