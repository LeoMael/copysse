import { ExternalLink } from "lucide-react";
import { isHttpsUrl } from "../../lib/url";
import { CommandBox } from "../CommandBox";
import { Button } from "../ui/button";

/**
 * Enlace que pidió abrir la operación (op:open_url). copysse nunca lo abre solo (la herramienta ya abre el
 * navegador; abrirlo también daría dos pestañas): solo al pulsar "Abrir enlace". Solo https://.
 */
export function OpenLink({ url, onOpen }: { url: string; onOpen: (url: string) => void }) {
  if (!isHttpsUrl(url)) return null;
  return (
    <div className="flex flex-col gap-2">
      <p className="text-[0.8125rem] text-muted-foreground">Si no se abrió el navegador solo, pulsa Abrir enlace.</p>
      <CommandBox command={url} label="Enlace" extra={
        <Button size="sm" onClick={() => onOpen(url)}><ExternalLink aria-hidden="true" /> Abrir enlace</Button>
      } />
    </div>
  );
}
