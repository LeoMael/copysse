// Traer skills de un archivo: lo que trae (ExtInspect) y la petición de instalarlo. Mismos nombres en Go (internal/desktop/dto_ext.go).
import type { ExtDetail, ExtKind } from "./extTypes";
import type { Line } from "./types";

/** Una extensión de un archivo. */
export interface ExtBundleItem {
  /** Su número en el archivo, desde 1 (ExtInspect). */
  index: number;
  kind: ExtKind;
  name: string;
  key: string;
  description: string;
  size: number;
  files: number;
  runsCode: boolean;
  plugin: boolean;
  /** Qué ejecuta. */
  code: string[];
  /** Variables con secreto: solo nombres. */
  secretNames: string[];
}

/** Lo que trae un archivo de extensiones. Nada es de fiar: texto plano saneado. */
export interface ExtBundle {
  path: string;
  tool: string;
  host: string;
  createdAt: string;
  /** Trae valores secretos, cifrados. */
  encrypted: boolean;
  items: ExtBundleItem[];
  /** La que se pidió ver (null = ninguna). */
  detail: ExtDetail | null;
  warnings: Line[];
}

export interface ExtImportReq {
  path: string;
  /** "" = la herramienta del paquete. */
  toTool: string;
  toAccount: string;
  replace: boolean;
  /** Instala los valores secretos que traiga: hace falta la frase de paso del paquete. */
  withSecrets: boolean;
  /** Instala también las que son plugins (confirmación de peligro ext_plugin). */
  allowPlugin: boolean;
}
