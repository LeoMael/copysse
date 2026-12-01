import { GitBranch } from "lucide-react";
import { CommandBox } from "../CommandBox";
import { CopyButton } from "../CopyButton";

interface Props {
  commands: string[];
  /** En paralelo a commands: de quién es la conversación si el comando la sigue como rama tuya ("" si es tuya). */
  forkOf?: string[];
}

/** Comandos para retomar las conversaciones traídas, cada uno con su botón Copiar (y, si es de otra persona, lo dice). */
export function ResumeCommands({ commands, forkOf = [] }: Props) {
  if (commands.length === 0) return null;
  return (
    <section className="flex flex-col gap-2" aria-label="Comandos para retomar">
      <div className="flex items-center justify-between gap-3">
        <h3 className="text-[0.8125rem] font-semibold">{commands.length === 1 ? "Comando para continuar" : `Comandos para continuar (${commands.length})`}</h3>
        {commands.length > 1 && <CopyButton text={commands.join("\n")} label="Copiar todos" />}
      </div>
      <ul className="flex flex-col gap-1.5">
        {commands.map((c, i) => (
          <li key={c} className="flex flex-col gap-1">
            <CommandBox command={c} />
            {forkOf[i] && (
              <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <GitBranch className="size-3.5 shrink-0" aria-hidden="true" />
                Es de {forkOf[i]}: este comando la sigue como rama tuya y la suya no cambia.
              </p>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
