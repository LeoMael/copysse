export interface ChatsForm {
  all: boolean;
  project: string;
  query: string;
  withMemory: boolean;
  withCheckpoints: boolean;
  /** null = la ruta por defecto (DefaultExportPath). */
  out: string | null;
}

export const EMPTY_CHATS: ChatsForm = { all: true, project: "", query: "", withMemory: false, withCheckpoints: false, out: null };
