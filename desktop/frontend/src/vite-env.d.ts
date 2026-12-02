/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_MOCK?: string;
}

/** La versión de copysse (info.productVersion de wails.json, vite.config.ts). */
declare const __APP_VERSION__: string;
