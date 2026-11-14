import { CommandBox } from "../CommandBox";
import { CopyButton } from "../CopyButton";

/** Comandos para retomar las sesiones importadas, cada uno con su botón de copiar. */
export function ResumeCommands({ commands }: { commands: string[] }) {
  if (commands.length === 0) return null;
  return (
    <section className="flex flex-col gap-2" aria-label="Comandos para retomar">
      <div className="flex items-center justify-between">
        <h3 className="text-[13px] font-semibold">Para retomar</h3>
        {commands.length > 1 && <CopyButton text={commands.join("\n")} label="Copiar todos" />}
      </div>
      <ul className="flex flex-col gap-1.5">
        {commands.map((c) => <li key={c}><CommandBox command={c} /></li>)}
      </ul>
    </section>
  );
}
