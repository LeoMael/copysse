// Lo que Wails v2 inyecta en la ventana (solo lo que usa el frontend).
interface WailsRuntime {
  EventsOn(name: string, cb: (...data: unknown[]) => void): () => void;
  OnFileDrop(cb: (x: number, y: number, paths: string[]) => void, useDropTarget: boolean): void;
  OnFileDropOff(): void;
  ClipboardSetText?(text: string): Promise<boolean>;
  BrowserOpenURL?(url: string): void;
}

interface Window {
  go?: { desktop?: { API?: Record<string, (...args: unknown[]) => Promise<unknown>> } };
  runtime?: WailsRuntime;
}
