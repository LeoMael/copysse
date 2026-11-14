export interface ChatsForm {
  /** Carpeta del proyecto por la que se filtra ("" = todos). */
  project: string;
  query: string;
  withMemory: boolean;
  withCheckpoints: boolean;
  /** null = la ruta por defecto (DefaultExportPath). */
  out: string | null;
}

export const EMPTY_CHATS: ChatsForm = { project: "", query: "", withMemory: false, withCheckpoints: false, out: null };
