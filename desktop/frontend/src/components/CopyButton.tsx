import { Copy } from "lucide-react";
import { copyText } from "../lib/clipboard";
import { useToasts } from "./toasts/ToastProvider";

export function CopyButton({ text, label = "Copiar" }: { text: string; label?: string }) {
  const toast = useToasts();
  const onClick = () =>
    copyText(text).then(
      () => toast("ok", "Copiado al portapapeles."),
      () => toast("error", "No se pudo copiar al portapapeles."),
    );
  return (
    <button type="button" className="btn btn-small" onClick={onClick}>
      <Copy size={14} aria-hidden="true" /> {label}
    </button>
  );
}
