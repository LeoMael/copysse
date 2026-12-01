import { useState } from "react";
import { FlowGrid, FlowStack } from "../../components/flow/FlowGrid";
import { useFileKind } from "../../hooks/queries";
import { AccountImportPanel } from "../receiveAccount/AccountImportPanel";
import { ChatsImportPanel } from "../receiveChats/ChatsImportPanel";
import { SkillsImportPanel } from "../receive/skills/SkillsImportPanel";
import type { ScreenProps } from "../types";
import { isKnownKind, NEXT_SECTIONS, type KnownKind } from "./fileKind";
import { FileSection } from "./FileSection";
import { ImportAside } from "./ImportAside";
import { PendingSections } from "./PendingSections";

interface Props extends ScreenProps {
  /** Lo que espera esta pantalla (sin él, cualquier archivo de copysse). */
  expected?: KnownKind;
  /** Al terminar, en lugar de volver al inicio. */
  onFinish?: { label: string; run: () => void };
}

/**
 * Traer un archivo en una sola pantalla, en apartados numerados: 1) soltarlo o elegirlo → copysse dice
 * qué contiene → 2…) los apartados de ese tipo (frase de paso, o contenido y carpeta) → un botón. El tipo
 * lo decide el contenido; mientras no hay archivo, lo que falta se ve en gris.
 */
export function ImportFlow({ expected, tool, account, path: initialPath, onNavigate, onFinish }: Props) {
  const [path, setPath] = useState(initialPath ?? "");
  const kind = useFileKind(path);
  const known = kind.data && isKnownKind(kind.data.kind) ? kind.data.kind : undefined;
  const home = onFinish ?? { label: "Volver al inicio", run: () => onNavigate({ screen: "home" }) };
  return (
    <FlowGrid>
      <FileSection expected={expected} path={path} onPath={setPath} kind={kind} />
      <FlowStack>{!path && <PendingSections titles={NEXT_SECTIONS[expected ?? "any"]} from={2} />}</FlowStack>
      {!known && <ImportAside path={path} kind={expected} />}
      {known === "account" && <AccountImportPanel key={path} path={path} tool={tool} account={account} onHome={home} />}
      {known === "extensions" && <SkillsImportPanel key={path} path={path} detail={kind.data?.detail ?? []} tool={tool} account={account} onHome={home} />}
      {known === "conversations" && <ChatsImportPanel key={path} path={path} onHome={home} />}
    </FlowGrid>
  );
}
