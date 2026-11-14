import { useState } from "react";
import { FileDrop } from "../../components/FileDrop";
import { useFileKind } from "../../hooks/queries";
import { AccountImportPanel } from "../receiveAccount/AccountImportPanel";
import { ChatsImportPanel } from "../receiveChats/ChatsImportPanel";
import type { WizardProps } from "../types";
import { CheckingFile, isKnownKind, OtherKindNote, UnknownFileNote, type KnownKind } from "./fileKind";

interface Props extends WizardProps {
  /** Lo que espera esta pantalla (sin él, cualquier archivo de copysse). */
  expected?: KnownKind;
  /** Al terminar, en lugar de volver al inicio. */
  onFinish?: { label: string; run: () => void };
}

const PROMPT: Record<KnownKind | "any", { prompt: string; hint: string; ext?: string }> = {
  any: { prompt: "Suelta aquí cualquier archivo de copysse", hint: "Conversaciones o una cuenta: copysse mira qué contiene." },
  account: { prompt: "Suelta aquí el archivo de tu cuenta", hint: "El que creaste en el otro equipo con «Llevar mi cuenta».", ext: ".copysse-auth" },
  conversations: { prompt: "Suelta aquí el archivo de conversaciones", hint: "El que creaste en el otro equipo con «Llevar conversaciones».", ext: ".copysse" },
};

/**
 * Traer un archivo en una sola pantalla: soltarlo (o elegirlo) → copysse dice qué contiene → el formulario
 * de ese tipo aparece debajo (frase de paso o carpeta) → un botón. El tipo lo decide el contenido.
 */
export function ImportFlow({ expected, tool, account, path: initialPath, onNavigate, onFinish }: Props) {
  const [path, setPath] = useState(initialPath ?? "");
  const kind = useFileKind(path);
  const p = PROMPT[expected ?? "any"];
  const known = kind.data && isKnownKind(kind.data.kind) ? kind.data.kind : undefined;
  const home = onFinish ?? { label: "Volver al inicio", run: () => onNavigate({ screen: "home" }) };
  return (
    <div className="flex flex-col gap-5">
      <FileDrop path={path} onPath={setPath} ext={p.ext} pickTitle="Abrir archivo de copysse" big={!path} prompt={p.prompt} hint={p.hint} />
      {path && kind.loading && <CheckingFile />}
      {path && kind.error && <UnknownFileNote detail={[]} error={kind.error} />}
      {path && kind.data?.kind === "unknown" && <UnknownFileNote detail={kind.data.detail ?? []} />}
      {expected && known && known !== expected && <OtherKindNote expected={expected} got={known} />}
      {known === "account" && <AccountImportPanel key={path} path={path} tool={tool} account={account} detail={kind.data?.detail ?? []} onHome={home} />}
      {known === "conversations" && <ChatsImportPanel key={path} path={path} onHome={home} />}
    </div>
  );
}
