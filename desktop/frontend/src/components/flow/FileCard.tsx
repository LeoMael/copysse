import { FileCheck2, FileText, FileX2, LoaderCircle } from "lucide-react";
import { cn } from "../../lib/cn";
import { Button } from "../ui/button";
import { PathText } from "./PathText";
import type { FileDropping } from "./useFileDrop";

/** Qué se sabe del archivo elegido: comprobándolo, reconocido o no válido. */
export interface FileStatus {
  tone: "busy" | "ok" | "danger";
  /** En dos o tres palabras ("Conversaciones", "Cuenta cifrada", "No es de copysse"). */
  label: string;
}

const TILE: Record<FileStatus["tone"] | "none", string> = {
  none: "bg-surface-muted text-muted-foreground",
  busy: "bg-surface-muted text-muted-foreground",
  ok: "bg-success-soft text-success",
  danger: "bg-danger-soft text-danger",
};

const BADGE: Record<FileStatus["tone"], string> = {
  busy: "bg-surface-muted text-muted-foreground ring-border",
  ok: "bg-success-soft text-success ring-success/25",
  danger: "bg-danger-soft text-danger ring-danger/25",
};

function StatusIcon({ status }: { status?: FileStatus }) {
  if (!status) return <FileText aria-hidden="true" />;
  if (status.tone === "busy") return <LoaderCircle className="animate-spin" aria-hidden="true" />;
  return status.tone === "ok" ? <FileCheck2 aria-hidden="true" /> : <FileX2 aria-hidden="true" />;
}

/**
 * El archivo ya elegido: nombre, carpeta, qué contiene y «Elegir otro…». Sigue aceptando que se suelte
 * otro encima. Es la misma tarjeta en Traer mi cuenta, Traer conversaciones e Importar archivo.
 */
export function FileCard({ path, drop, status }: { path: string; drop: FileDropping; status?: FileStatus }) {
  return (
    <div {...drop.target} role="group" aria-label="Archivo elegido"
      className={cn("flex items-center gap-3 rounded-lg border bg-surface px-3.5 py-3 transition-colors",
        drop.over ? "border-primary bg-primary-soft/50 ring-1 ring-primary" : "border-border")}>
      <span className={cn("flex size-10 shrink-0 items-center justify-center rounded-lg [&_svg]:size-5", TILE[status?.tone ?? "none"])}>
        <StatusIcon status={status} />
      </span>
      <PathText path={path} />
      {status && (
        <span role="status" className={cn("shrink-0 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset", BADGE[status.tone])}>
          {status.label}
        </span>
      )}
      <Button size="sm" onClick={drop.pick}>Elegir otro…</Button>
    </div>
  );
}
