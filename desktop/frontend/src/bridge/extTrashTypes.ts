// La papelera de extensiones. Mismos nombres en Go (internal/desktop/dto_ext.go).
import type { ExtKind, ExtScope } from "./extTypes";
import type { Line } from "./types";

/** Una extensión en la papelera (30 días). */
export interface TrashedExt {
  id: string;
  tool: string;
  /** "" si era del equipo. */
  account: string;
  scope: ExtScope;
  kind: ExtKind;
  name: string;
  key: string;
  description: string;
  size: number;
  path: string;
  deletedAt: string;
  expiresAt: string;
  /** No está como se guardó ("" = sí): se devuelve con StartExtTrashRecover y no caduca sola. */
  problem: string;
}
export interface ExtTrash {
  entries: TrashedExt[];
  size: number;
  /** Las que no se pueden leer: solo se borran al vaciar. */
  broken: number;
  warnings: Line[];
}
