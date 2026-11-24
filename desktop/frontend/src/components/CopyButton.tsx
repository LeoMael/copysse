import { Check, Copy } from "lucide-react";
import { useEffect, useState } from "react";
import { copyText } from "../lib/clipboard";
import { useToasts } from "./toasts/ToastProvider";
import { Button } from "./ui/button";

/** Copia un texto al portapapeles; durante un momento dice «Copiado» (y lo anuncia el aviso). */
export function CopyButton({ text, label = "Copiar" }: { text: string; label?: string }) {
  const toast = useToasts();
  const [copied, setCopied] = useState(false);
  useEffect(() => {
    if (!copied) return;
    const t = setTimeout(() => setCopied(false), 1800);
    return () => clearTimeout(t);
  }, [copied]);
  const onClick = () =>
    copyText(text).then(
      () => { setCopied(true); toast("ok", "Copiado al portapapeles."); },
      () => toast("error", "No se pudo copiar al portapapeles."),
    );
  return (
    <Button size="sm" variant="secondary" onClick={onClick}>
      {copied ? <Check className="text-success" aria-hidden="true" /> : <Copy aria-hidden="true" />}
      {copied ? "Copiado" : label}
    </Button>
  );
}
