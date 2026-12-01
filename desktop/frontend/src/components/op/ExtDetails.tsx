import type { ExtCode } from "../../bridge/extTypes";
import { Callout } from "../Callout";

/** Instalar algo que ejecuta código (runs_code): qué ejecuta cada una. */
export function CodeDetails({ code }: { code: ExtCode[] }) {
  return (
    <div role="group" aria-label="Qué ejecuta" className="flex flex-col gap-2 text-[13px]">
      <ul className="flex max-h-48 flex-col gap-1 overflow-y-auto">
        {code.map((c, i) => (
          <li key={i} className="flex flex-wrap items-baseline gap-x-2">
            <span className="font-medium">{c.key}</span>
            <code className="text-[12.5px] break-all">{c.detail}</code>
          </li>
        ))}
      </ul>
      <p className="text-muted-foreground">Se ejecuta con tus permisos cuando la herramienta la use. Instálala solo si te fías de quien la hizo.</p>
    </div>
  );
}

/** Llevar valores secretos (with_secrets): cuáles, nunca su valor. */
export function SecretsDetails({ names }: { names: string[] }) {
  return (
    <Callout tone="danger" role="group" aria-label="Secretos que viajan" title="Viajan también estos secretos">
      <ul className="flex flex-col gap-0.5 pl-4">{names.map((n, i) => <li key={i} className="list-disc"><code className="text-[12.5px]">{n}</code></li>)}</ul>
      <p>Si no los necesitas allí, responde «No» y repítelo sin los secretos.</p>
    </Callout>
  );
}
