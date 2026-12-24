import { useState } from "react";
import type { ExtDetail, ExtItem } from "../../bridge/extTypes";
import { useBundleExt, useExtDetail, useRemoteExt } from "../../hooks/extQueries";
import type { Query } from "../../hooks/useQuery";
import { formatSize } from "../../lib/format";
import { Callout } from "../Callout";
import { ErrorNote } from "../ErrorNote";
import { LineList } from "../LineList";
import { Detail } from "../shell/Detail";
import { Button } from "../ui/button";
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

function Code({ code, plugin }: { code: string[]; plugin: boolean }) {
  if (code.length === 0) return null;
  return (
    <Callout tone={plugin ? "danger" : "warn"} role="group" aria-label="Qué ejecuta"
      title={plugin ? "Es también un plugin o lleva uno dentro: puede ejecutar código al abrir una sesión, sin usarla" : "Ejecuta, o puede ejecutar, código cuando la herramienta la usa"}>
      <ul className="flex flex-col gap-0.5 pl-4">{code.map((c, i) => <li key={i} className="list-disc"><code className="text-[0.78125rem] break-all">{c}</code></li>)}</ul>
    </Callout>
  );
}

function Body({ main, shown, file, onFile }: BodyProps) {
  const d = main.data;
  if (!d) return main.error ? <ErrorNote message={main.error} todo="vuelve a mirar la lista: puede que haya cambiado." /> : loading;
  const x = d.item;
  return (
    <>
      <div className="flex flex-wrap items-center gap-1.5"><ExtBadges kind={x.kind} origin={x.origin} runsCode={x.runsCode} plugin={x.plugin} secrets={x.hasSecrets} />
        {x.size > 0 && <span className="text-xs text-muted-foreground">{formatSize(x.size)}</span>}</div>
      {x.description && <p className="text-[0.8125rem]">{x.description}</p>}
      {x.path && <p className="text-xs break-all text-muted-foreground">{x.path}</p>}
      <LineList lines={d.warnings} label="Avisos" />
      <Code code={d.code} plugin={x.plugin} />
      {!d.content && d.files.length === 0 ? <p className="text-[0.8125rem] text-muted-foreground">No tiene archivos que leer: copysse solo muestra sus datos.</p> : (
        <div className="@container"><div className="grid gap-4 @lg:grid-cols-[minmax(0,12rem)_minmax(0,1fr)]">
          <ExtFileList files={d.files} current={file || d.content?.path || ""} onPick={onFile} />
          <div className="min-w-0">
            <ErrorNote message={shown.error} />
            {shown.loading && loading}
            {shown.data?.content && <ExtText content={shown.data.content} />}
          </div>
        </div></div>
      )}
    </>
  );
}

interface Props extends BodyProps { title: string; description: string; onClose: () => void }

function Viewer({ title, description, onClose, ...body }: Props) {
  return (
    <Detail title={title} description={description} className="max-w-[clamp(54rem,66vw,84rem)]" onClose={onClose}
      footer={<Button autoFocus data-autofocus onClick={onClose}>Cerrar</Button>}>
      <Body {...body} />
    </Detail>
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
export function RemoteExtViewer({ server, ext, onClose }: { server: string; ext: { ref: string; name: string; space: string }; onClose: () => void }) {
  const [file, setFile] = useState("");
  const main = useRemoteExt(server, ext.space, ext.ref);
  const shown = useRemoteExt(server, ext.space, ext.ref, file);
  return <Viewer title={ext.name} description={`En ${server}. Verla no instala nada.`} main={main} shown={shown} file={file} onFile={setFile} onClose={onClose} />;
}

/** Ver una de un archivo antes de traerla: no instala nada. */
export function BundleExtViewer({ path, item, onClose }: { path: string; item: { index: number; name: string }; onClose: () => void }) {
  const [file, setFile] = useState("");
  const main = useBundleExt(path, item.index);
  const shown = useBundleExt(path, item.index, file);
  return <Viewer title={item.name} description="En el archivo. Verla no instala nada." main={main} shown={shown} file={file} onFile={setFile} onClose={onClose} />;
}
