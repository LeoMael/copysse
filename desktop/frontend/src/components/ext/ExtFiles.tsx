import type { ExtContent, ExtFile } from "../../bridge/extTypes";
import { cn } from "../../lib/cn";
import { formatSize } from "../../lib/format";
import { Callout } from "../Callout";

interface ListProps {
  files: ExtFile[];
  /** El que se ve. */
  current: string;
  onPick: (path: string) => void;
}

/** Los archivos de una extensión; los que se ejecutan lo dicen. */
export function ExtFileList({ files, current, onPick }: ListProps) {
  return (
    <ul aria-label="Archivos" className="flex max-h-72 flex-col gap-0.5 overflow-y-auto">
      {files.map((f) => (
        <li key={f.path}>
          <button type="button" aria-current={f.path === current} onClick={() => onPick(f.path)}
            className={cn("flex w-full flex-col rounded-md px-2 py-1.5 text-left text-[0.8125rem] hover:bg-surface-muted", f.path === current && "bg-primary-soft text-primary-soft-foreground")}>
            <span className="break-all">{f.path}</span>
            <span className="text-xs text-muted-foreground">{[formatSize(f.size), f.executable && "ejecutable", f.binary && "binario"].filter(Boolean).join(" · ")}</span>
          </button>
        </li>
      ))}
    </ul>
  );
}

/** El contenido de un archivo: texto plano, tal cual; nunca se interpreta. */
export function ExtText({ content }: { content: ExtContent }) {
  if (content.binary) return <p className="text-[0.8125rem] text-muted-foreground">Es un archivo binario: no se puede leer aquí.</p>;
  return (
    <div className="flex min-w-0 flex-col gap-2">
      {content.redacted && <Callout tone="warn">Los posibles secretos salen tapados.</Callout>}
      <pre aria-label={`Contenido de ${content.path}`} tabIndex={0}
        className="max-h-[max(45vh,calc(100vh-30rem))] min-h-32 overflow-auto rounded-md border border-border bg-surface-muted/50 p-3 font-mono text-[0.78125rem] leading-5 break-words whitespace-pre-wrap">{content.text}</pre>
      {content.truncated && <p className="text-xs text-muted-foreground">Es muy largo: solo se ve el principio.</p>}
    </div>
  );
}
