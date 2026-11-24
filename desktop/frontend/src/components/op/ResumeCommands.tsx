import { CommandBox } from "../CommandBox";
import { CopyButton } from "../CopyButton";

/** Comandos para retomar las conversaciones traídas, cada uno con su botón Copiar. */
export function ResumeCommands({ commands }: { commands: string[] }) {
  if (commands.length === 0) return null;
  return (
    <section className="flex flex-col gap-2" aria-label="Comandos para retomar">
      <div className="flex items-center justify-between gap-3">
        <h3 className="text-[13px] font-semibold">{commands.length === 1 ? "Comando para continuar" : `Comandos para continuar (${commands.length})`}</h3>
        {commands.length > 1 && <CopyButton text={commands.join("\n")} label="Copiar todos" />}
      </div>
      <ul className="flex flex-col gap-1.5">
        {commands.map((c) => <li key={c}><CommandBox command={c} /></li>)}
      </ul>
    </section>
  );
}
