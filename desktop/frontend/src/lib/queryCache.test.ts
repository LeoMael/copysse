import { QueryCache } from "./queryCache";

function deferred<T>() {
  let resolve!: (v: T) => void;
  const promise = new Promise<T>((r) => { resolve = r; });
  return { promise, resolve };
}

describe("QueryCache (stale-while-revalidate)", () => {
  it("una sola petición a la vez por clave y los datos quedan guardados", async () => {
    const cache = new QueryCache();
    const fetcher = vi.fn(async () => 1);
    await Promise.all([cache.fetch("a", fetcher), cache.fetch("a", fetcher)]);
    expect(fetcher).toHaveBeenCalledTimes(1);
    expect(cache.read<number>("a")).toMatchObject({ data: 1, fetching: false });
  });

  it("caduca por tiempo, y hasta entonces no hace falta volver a pedir", async () => {
    let now = 1000;
    const cache = new QueryCache(() => now);
    expect(cache.isStale("a", 5000)).toBe(true);
    await cache.fetch("a", async () => "x");
    expect(cache.isStale("a", 5000)).toBe(false);
    now += 6000;
    expect(cache.isStale("a", 5000)).toBe(true);
  });

  it("al volver a pedir se siguen viendo los datos anteriores", async () => {
    const cache = new QueryCache();
    await cache.fetch("a", async () => "viejo");
    const d = deferred<string>();
    const run = cache.fetch("a", () => d.promise);
    expect(cache.read("a")).toMatchObject({ data: "viejo", fetching: true });
    d.resolve("nuevo");
    await run;
    expect(cache.read("a")).toMatchObject({ data: "nuevo", fetching: false });
  });

  it("invalidar por prefijo vuelve a pedir solo lo que se está viendo; lo demás queda caducado", async () => {
    const cache = new QueryCache();
    const seen = vi.fn(async () => 1);
    const hidden = vi.fn(async () => 2);
    const other = vi.fn(async () => 3);
    await cache.fetch("accounts:claude", seen);
    await cache.fetch("accounts:codex", hidden);
    await cache.fetch("tools", other);
    const off = cache.subscribe("accounts:claude", () => {});
    cache.invalidate(["accounts"]);
    await Promise.resolve();
    expect(seen).toHaveBeenCalledTimes(2);
    expect(hidden).toHaveBeenCalledTimes(1);
    expect(cache.isStale("accounts:codex", Infinity)).toBe(true);
    expect(cache.isStale("tools", Infinity)).toBe(false);
    expect(other).toHaveBeenCalledTimes(1);
    off();
  });

  it("invalidar durante una petición la repite al terminar (nunca se queda un dato viejo)", async () => {
    const cache = new QueryCache();
    const first = deferred<number>();
    const fetcher = vi.fn().mockReturnValueOnce(first.promise).mockResolvedValue(2);
    cache.subscribe("k", () => {});
    const run = cache.fetch("k", fetcher);
    cache.invalidate(["k"]);
    first.resolve(1);
    await run;
    await vi.waitFor(() => expect(cache.read("k").data).toBe(2));
    expect(fetcher).toHaveBeenCalledTimes(2);
  });

  it("un error se guarda en lenguaje llano sin borrar los datos anteriores", async () => {
    const cache = new QueryCache();
    await cache.fetch("a", async () => "ok");
    await cache.fetch("a", () => Promise.reject("sin conexión con el backend"));
    expect(cache.read("a")).toMatchObject({ data: "ok", error: "sin conexión con el backend" });
  });
});
