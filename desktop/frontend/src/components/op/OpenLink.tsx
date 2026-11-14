import { ExternalLink } from "lucide-react";
import { isHttpsUrl } from "../../lib/url";
import { CopyButton } from "../CopyButton";

/**
 * Enlace que pidió abrir la operación (op:open_url). copysse nunca lo abre solo (la herramienta ya abre el
 * navegador; abrirlo también daría dos pestañas): solo al pulsar "Abrir enlace". Solo https://.
 */
export function OpenLink({ url, onOpen }: { url: string; onOpen: (url: string) => void }) {
  if (!isHttpsUrl(url)) return null;
  return (
    <div className="stack open-link">
      <p>Si no se abrió el navegador solo, pulsa Abrir enlace.</p>
      <div className="command-box" role="group" aria-label="Enlace">
        <code className="url-text">{url}</code>
        <span className="actions">
          <button type="button" className="btn btn-small" onClick={() => onOpen(url)}>
            <ExternalLink size={14} aria-hidden="true" /> Abrir enlace
          </button>
          <CopyButton text={url} />
        </span>
      </div>
    </div>
  );
}
