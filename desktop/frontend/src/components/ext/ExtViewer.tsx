import { useState } from "react";
import type { ExtDetail, ExtItem } from "../../bridge/extTypes";
import { useExtDetail, useRemoteExt } from "../../hooks/extQueries";
import type { Query } from "../../hooks/useQuery";
import { formatSize } from "../../lib/format";
import { Callout } from "../Callout";
import { ErrorNote } from "../ErrorNote";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { Dialog, DialogContent, DialogFooter } from "../ui/dialog";
import { Skeleton } from "../ui/skeleton";
import { ExtBadges } from "./ExtBadges";
import { ExtFileList, ExtText } from "./ExtFiles";

interface BodyProps {
  /** Los datos con el archivo principal, y los del archivo elegido. */
  main: Query<ExtDetail>;
  shown: Query<ExtDetail>;
  file: string;
  onFile: (path: string) => void;
}

const loading = <div role="status" aria-label="Leyendo…"><Skeleton className="h-40" /></div>;

function Code({ code }: { code: string[] }) {
  if (code.length === 0) return null;
  return (
    <Callout tone="warn" role="group" aria-label="Qué ejecuta" title="Ejecuta código cuando la herramienta la usa">
      <ul className="flex flex-col gap-0.5 pl-4">{code.map((c, i) => <li key={i} className="list-disc"><code className="text-[12.5px] break-all">{c}</code></li>)}</ul>
    </Callout>
  );
}

function Body({ main, shown, file, onFile }: BodyProps) {
  const d = main.data;
  if (!d) return main.error ? <ErrorNote message={main.error} todo="vuelve a mirar la lista: puede que haya cambiado." /> : loading;
  const x = d.item;
  return (
    <>
      <div className="flex flex-wrap items-center gap-1.5"><ExtBadges kind={x.kind} origin={x.origin} runsCode={x.runsCode} secrets={x.hasSecrets} />
        {x.size > 0 && <span className="text-xs text-muted-foreground">{formatSize(x.size)}</span>}</div>
      {x.description && <p className="text-[13px]">{x.description}</p>}
      {x.path && <p className="text-xs break-all text-muted-foreground">{x.path}</p>}
      <LineList lines={d.warnings} label="Avisos" />
      <Code code={d.code} />
      {!d.content && d.files.length === 0 ? <p className="text-[13px] text-muted-foreground">No tiene archivos que leer: copysse solo muestra sus datos.</p> : (
        <div className="grid gap-4 sm:grid-cols-[190px_minmax(0,1fr)]">
          <ExtFileList files={d.files} current={file || d.content?.path || ""} onPick={onFile} />
          <div className="min-w-0">
            <ErrorNote message={shown.error} />
            {shown.loading && loading}
            {shown.data?.content && <ExtText content={shown.data.content} />}
          </div>
        </div>
      )}
    </>
  );
}

interface Props extends BodyProps { title: string; description: string; onClose: () => void }

function Viewer({ title, description, onClose, ...body }: Props) {
  return (
    <Dialog open>
      <DialogContent title={title} description={description} onEscape={onClose} closable className="max-w-[860px]">
        <Body {...body} />
        <DialogFooter><Button autoFocus data-autofocus onClick={onClose}>Cerrar</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** Ver una extensión de este equipo: sus datos, sus archivos y su contenido (texto plano). */
export function ExtViewer({ item, place, onClose }: { item: ExtItem; place: string; onClose: () => void }) {
  const [file, setFile] = useState("");
  const main = useExtDetail(item);
  const shown = useExtDetail(item, file);
  return <Viewer title={item.name} description={place} main={main} shown={shown} file={file} onFile={setFile} onClose={onClose} />;
}

/** Ver una del servidor sin instalarla: se baja y se descifra en una carpeta temporal que se borra. */
export function RemoteExtViewer({ server, ext, onClose }: { server: string; ext: { ref: string; name: string }; onClose: () => void }) {
  const [file, setFile] = useState("");
  const main = useRemoteExt(server, ext.ref);
  const shown = useRemoteExt(server, ext.ref, file);
  return <Viewer title={ext.name} description={`En ${server}. Verla no instala nada.`} main={main} shown={shown} file={file} onFile={setFile} onClose={onClose} />;
}
