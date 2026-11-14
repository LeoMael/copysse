import { Copy } from "lucide-react";
import { copyText } from "../lib/clipboard";
import { useToasts } from "./toasts/ToastProvider";
import { Button } from "./ui/button";

export function CopyButton({ text, label = "Copiar" }: { text: string; label?: string }) {
  const toast = useToasts();
  const onClick = () =>
    copyText(text).then(
      () => toast("ok", "Copiado al portapapeles."),
      () => toast("error", "No se pudo copiar al portapapeles."),
    );
  return (
    <Button size="sm" variant="secondary" onClick={onClick}>
      <Copy aria-hidden="true" /> {label}
    </Button>
  );
}
