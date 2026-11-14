import type { AuthExportMode } from "../../bridge/types";

/** Lo elegido en el asistente A. Sin secretos: la frase de paso vive solo en el DOM. */
export interface SendForm {
  mode: AuthExportMode | null;
  via: "file" | "ssh";
  /** null = la ruta por defecto (DefaultAuthExportPath). */
  out: string | null;
  host: string;
  remote: string;
  /** Se decide al salir del paso 2: hay que crear la llave. */
  keyStep: boolean;
}

export const EMPTY_SEND: SendForm = { mode: null, via: "file", out: null, host: "", remote: "", keyStep: false };
