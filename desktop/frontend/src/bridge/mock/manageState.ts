// Estado simulado de la gestión (v0.4.0): papelera de conversaciones, skills de este equipo y del servidor, lo que hay abierto
// en el servidor y el nombre del equipo. Nunca guarda secretos.
import type { ExtFavorite, ExtItem, RemoteExt, TrashedExt } from "../extTypes";
import type { DeviceInfo, RemoteChat, RemoteProc } from "../sessionTypes";
import type { Session } from "../types";
import type { TrashedChat } from "../chatTypes";
import { initialExtItems, initialRemoteExts } from "./extData";
import { initialRemoteChats, initialRemoteProcs } from "./remoteSessionData";

/** Una conversación en la papelera, con lo que hace falta para devolverla a su sitio. */
export interface MockTrashed { entry: TrashedChat; key: string; session: Session }
export interface MockTrashedExt { entry: TrashedExt; item: ExtItem }

export class ManageState {
  chatTrash: MockTrashed[] = [];
  exts: ExtItem[] = initialExtItems();
  extTrash: MockTrashedExt[] = [];
  favorites: ExtFavorite[] = [{ kind: "skill", name: "revisar-pr", key: "skill:revisar-pr" }];
  remoteExts: RemoteExt[] = initialRemoteExts();
  /** Lo que hay abierto en el servidor además de los traspasos. */
  remoteChats: RemoteChat[] = initialRemoteChats();
  remoteProcs: RemoteProc[] = initialRemoteProcs();
  /** copysse no está en el servidor, o es demasiado antiguo para decir qué hay abierto ("" = responde). */
  sessionsMissing: "" | "no_copysse" | "old_copysse" = "";
  device: DeviceInfo = { name: "fedora-pc", aliases: ["fedora"], createdAt: "2026-11-30T09:00:00Z" };
  private seq = 0;

  /** Un id nuevo de papelera. */
  trashId(prefix: string): string {
    return `${prefix}-20261130-1000${String(++this.seq).padStart(2, "0")}-0000000${this.seq % 10}`;
  }

  isFavorite(key: string): boolean {
    return this.favorites.some((f) => f.key === key);
  }
}
