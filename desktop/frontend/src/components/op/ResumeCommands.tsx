import { CopyButton } from "../CopyButton";

/** Comandos para retomar las sesiones importadas, cada uno con su botón de copiar. */
export function ResumeCommands({ commands }: { commands: string[] }) {
  if (commands.length === 0) return null;
  return (
    <section className="resume" aria-label="Comandos para retomar">
      <div className="resume-head">
        <h3>Para retomar</h3>
        {commands.length > 1 && <CopyButton text={commands.join("\n")} label="Copiar todos" />}
      </div>
      <ul>
        {commands.map((c) => (
          <li key={c}>
            <code>{c}</code>
            <CopyButton text={c} />
          </li>
        ))}
      </ul>
    </section>
  );
}
