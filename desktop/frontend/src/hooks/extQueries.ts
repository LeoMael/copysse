// Lecturas de Gestión → Skills y de las subidas a tus workspaces. Las claves empiezan por su grupo de MUTABLE_QUERIES:
// cualquier operación las invalida.
import { useCallback } from "react";
import { useBridge, useQueryCache } from "../bridge/context";
import type { ExtBundle } from "../bridge/extBundleTypes";
import type { ExtDetail, ExtFavorite, ExtInventory, ExtMatrix, ExtRef, ExtTrash, RemoteExtList } from "../bridge/extTypes";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

const refKey = (r: ExtRef) => JSON.stringify([r.tool, r.account, r.scope, r.kind, r.name, r.origin, r.project]);

/** Las extensiones de todas las herramientas y cuentas (y las de `project`, si se da). */
export function useExtList(project = ""): Query<ExtInventory> {
  const bridge = useBridge();
  return useQuery(`extList:${project}`, () => bridge.ExtList(project), MINUTE);
}

/** En qué cuentas está cada una y si es igual. "" = todas las herramientas; null = no se pide. */
export function useExtMatrix(tool: string | null = ""): Query<ExtMatrix> {
  const bridge = useBridge();
  return useQuery(tool === null ? null : `extMatrix:${tool}`, () => bridge.ExtMatrix(tool!), MINUTE);
}

/** Los archivos y el contenido de una extensión de este equipo (file "" = el principal). null = no se pide. */
export function useExtDetail(ref: ExtRef | null, file = ""): Query<ExtDetail> {
  const bridge = useBridge();
  return useQuery(ref ? `extDetail:${refKey(ref)}:${file}` : null, () => bridge.ExtShow(ref!, file), MINUTE);
}

/** El archivo que propone «Guardar en un archivo». */
export function useExtExportPath(tool: string, enabled = true): Query<string> {
  const bridge = useBridge();
  return useQuery(tool && enabled ? `exportPath:ext:${tool}` : null, () => bridge.DefaultExtExportPath(tool), MINUTE);
}

/** La papelera de skills. */
export function useExtTrash(enabled = true): Query<ExtTrash> {
  const bridge = useBridge();
  return useQuery(enabled ? "extTrash" : null, () => bridge.ExtTrash(), MINUTE);
}

export function useExtFavorites(): Query<ExtFavorite[]> {
  const bridge = useBridge();
  return useQuery("extFavorites", () => bridge.ExtFavorites(), 5 * MINUTE);
}

const FAVORITE_QUERIES = ["extFavorites", "extList", "extMatrix", "extDetail", "remoteExts", "remoteExt", "serverContent"] as const;

/** Marca o desmarca una favorita; las vistas que la enseñan se actualizan solas. Si falla, rechaza con { message }. */
export function useSetFavorite(): (ext: { kind: string; name: string }, on: boolean) => Promise<void> {
  const bridge = useBridge();
  const cache = useQueryCache();
  return useCallback(async (ext, on) => {
    await bridge.ExtFavoriteSet(ext.kind, ext.name, on);
    cache.invalidate(FAVORITE_QUERIES);
  }, [bridge, cache]);
}

/** Las extensiones de un workspace (una conexión). undefined o null = no se pide. */
export function useRemoteExts(server: string | null | undefined, space: string): Query<RemoteExtList> {
  const bridge = useBridge();
  return useQuery(server == null ? null : `remoteExts:${server}:${space}`, () => bridge.ExtRemoteList(server!, space), MINUTE);
}

/** Una extensión del servidor (se baja y se descifra): `ref` es RemoteExt.ref. null = no se pide. */
export function useRemoteExt(server: string, space: string, ref: string | null, file = ""): Query<ExtDetail> {
  const bridge = useBridge();
  return useQuery(ref ? `remoteExt:${server}:${space}:${ref}:${file}` : null, () => bridge.ExtRemoteShow(server, space, ref!, file), MINUTE);
}

/** Qué trae un archivo de skills y qué ejecuta, sin instalar nada. */
export function useExtBundle(path: string): Query<ExtBundle> {
  const bridge = useBridge();
  return useQuery(path ? `extBundle:${path}` : null, () => bridge.ExtInspect(path, 0, ""), MINUTE);
}

/** Una skill de un archivo, entera (index: ExtBundleItem.index). */
export function useBundleExt(path: string, index: number, file = ""): Query<ExtDetail> {
  const bridge = useBridge();
  return useQuery(`extBundle:${path}:${index}:${file}`, async () => {
    const { detail } = await bridge.ExtInspect(path, index, file);
    if (!detail) throw { message: "esa skill ya no está en el archivo" };
    return detail;
  }, MINUTE);
}
