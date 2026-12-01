import type { ChatMessage } from "../../bridge/chatTypes";
import { cn } from "../../lib/cn";
import { formatDate } from "../../lib/format";
import { Badge } from "../ui/badge";
import { Disclosure } from "../ui/collapsible";
import { preview, stepName, stepsTitle } from "./chatBlocks";

function Cut({ m }: { m: ChatMessage }) {
  return m.truncated ? <p className="text-xs text-muted-foreground">El texto es muy largo: esto es solo el principio.</p> : null;
}

/** Lo que dijiste tú (a la derecha, con fondo) o el agente. Siempre texto plano: los enlaces no se pulsan. */
export function SaidMessage({ message: m, agent }: { message: ChatMessage; agent: string }) {
  const mine = m.role === "user";
  return (
    <li data-role={m.role} className={cn("flex flex-col gap-1 rounded-lg border px-4 py-3",
      mine ? "ml-auto w-fit max-w-[min(88%,48rem)] border-primary/20 bg-primary-soft/60" : "mr-[4%] max-w-[56rem] border-border bg-surface")}>
      <p className="flex flex-wrap items-baseline gap-x-2 text-xs">
        <span className={cn("font-semibold", mine ? "text-primary-soft-foreground" : "text-foreground")}>{mine ? "Tú" : agent}</span>
        {m.at && <time dateTime={m.at} className="text-muted-foreground">{formatDate(m.at)}</time>}
      </p>
      <p className="whitespace-pre-wrap text-sm leading-6 [overflow-wrap:anywhere]">{m.text || "(sin texto)"}</p>
      <Cut m={m} />
    </li>
  );
}

function StepLabel({ m }: { m: ChatMessage }) {
  const start = preview(m.text);
  return (
    <span className="text-left [overflow-wrap:anywhere]">
      {stepName(m)}{m.sidechain && m.kind !== "text" && " (subagente)"}
      {start && <span className="font-normal text-muted-foreground/90"> · {start}</span>}
    </span>
  );
}

/** Un paso del agente: plegado y, al abrirlo, su texto tal cual. */
function Step({ m }: { m: ChatMessage }) {
  return (
    <Disclosure label={<StepLabel m={m} />} className="[&_svg]:shrink-0">
      <div className="flex flex-col gap-1 pb-1">
        <pre role="group" tabIndex={0} aria-label={stepName(m)}
          className="max-h-80 overflow-y-auto whitespace-pre-wrap rounded-md border border-border bg-surface-muted/60 px-3 py-2 text-xs leading-5 [overflow-wrap:anywhere]">
          {m.text || "(sin texto)"}
        </pre>
        <Cut m={m} />
      </div>
    </Disclosure>
  );
}

/** Los pasos seguidos del agente (razonamiento, herramientas…), plegados juntos. */
export function StepsItem({ messages }: { messages: ChatMessage[] }) {
  const list = <ul className="flex flex-col gap-0.5">{messages.map((m) => <li key={m.n}><Step m={m} /></li>)}</ul>;
  return (
    <li data-role="steps" className="flex flex-col border-l-2 border-border pl-3">
      {messages.length === 1 ? list : (
        <Disclosure label={<>{stepsTitle(messages)}{messages.some((m) => m.sidechain) && <Badge>con subagentes</Badge>}</>}>{list}</Disclosure>
      )}
    </li>
  );
}
