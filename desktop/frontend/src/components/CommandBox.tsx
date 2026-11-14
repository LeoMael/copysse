import { CopyButton } from "./CopyButton";

/** Un comando para pegar en una terminal, con su botón Copiar. */
export function CommandBox({ command, label = "Comando" }: { command: string; label?: string }) {
  return (
    <div className="command-box" role="group" aria-label={label}>
      <code>{command}</code>
      <CopyButton text={command} />
    </div>
  );
}
