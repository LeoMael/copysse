// Qué contiene un archivo (DetectFile) y a qué asistente lleva. El backend mira el contenido, no la extensión.
import { LoaderCircle } from "lucide-react";
import { useBridge } from "../../bridge/context";
import type { FileKindId, Line } from "../../bridge/types";
import { LineList } from "../../components/LineList";
import { useLoad } from "../../hooks/useLoad";
import type { Navigate, ScreenId } from "../types";

type KnownKind = Exclude<FileKindId, "unknown">;

/** El asistente de cada tipo y cómo se dice en una frase. */
export const KIND_INFO: Record<KnownKind, { screen: ScreenId; contains: string; wizard: string }> = {
  conversations: { screen: "receiveChats", contains: "conversaciones", wizard: "Traer conversaciones" },
  account: { screen: "receiveAccount", contains: "una cuenta", wizard: "Traer mi cuenta" },
};

export function isKnownKind(kind: FileKindId | undefined): kind is KnownKind {
  return kind === "conversations" || kind === "account";
}

export interface FileKindState {
  /** undefined mientras se comprueba (o sin archivo). */
  kind: FileKindId | undefined;
  detail: Line[];
  error: string | undefined;
  checking: boolean;
}

export function useFileKind(path: string): FileKindState {
  const bridge = useBridge();
  const r = useLoad(() => (path ? bridge.DetectFile(path) : Promise.resolve(null)), `detect:${path}`);
  return { kind: r.loading ? undefined : r.data?.kind, detail: r.data?.detail ?? [], error: r.error, checking: !!path && r.loading };
}

export const UNKNOWN_TODO = "Elige el archivo que creaste con copysse en el otro equipo: un paquete de conversaciones o un archivo de cuenta.";

/** El archivo no es de copysse: se dice en lenguaje llano, con el detalle del backend. */
export function UnknownFileNote({ detail, error }: { detail: Line[]; error?: string }) {
  return (
    <div className="error-note" role="alert">
      <p>{error ?? "Este archivo no es de copysse: no contiene conversaciones ni una cuenta."}</p>
      {!error && <LineList lines={detail} />}
      <p className="todo"><strong>Qué hacer:</strong> {UNKNOWN_TODO}</p>
    </div>
  );
}

export function CheckingFile() {
  return (
    <p className="muted" role="status">
      <LoaderCircle className="spin" size={16} aria-hidden="true" /> Comprobando qué contiene el archivo…
    </p>
  );
}

interface CheckProps {
  path: string;
  /** Lo que espera este asistente. */
  expected: KnownKind;
  check: FileKindState;
  tool?: string;
  onNavigate: Navigate;
}

/**
 * Debajo de la zona de soltar de un asistente: si el archivo es del otro tipo, una tarjeta que
 * lleva al asistente adecuado; si no es de copysse, el error en lenguaje llano.
 */
export function FileKindCheck({ path, expected, check, tool, onNavigate }: CheckProps) {
  if (!path) return null;
  if (check.checking) return <CheckingFile />;
  if (check.error || check.kind === "unknown") return <UnknownFileNote detail={check.detail} error={check.error} />;
  if (!isKnownKind(check.kind) || check.kind === expected) return null;
  const other = KIND_INFO[check.kind];
  return (
    <section className="redirect-card" aria-label="Otro tipo de archivo">
      <p><strong>Este archivo contiene {other.contains}, no {KIND_INFO[expected].contains}.</strong></p>
      <p className="muted">Se trae con otro asistente; ya lleva el archivo elegido.</p>
      <button type="button" className="btn btn-primary" onClick={() => onNavigate({ screen: other.screen, tool, path })}>
        Abrir {other.wizard}
      </button>
    </section>
  );
}
