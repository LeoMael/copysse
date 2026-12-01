import type { FileKind } from "../../bridge/types";
import { FileDrop } from "../../components/FileDrop";
import { FlowSection } from "../../components/flow/FlowSection";
import type { Query } from "../../hooks/useQuery";
import { fileStatus, isKnownKind, type KnownKind } from "./fileKind";
import { OtherKindNote } from "./OtherKindNote";
import { UnknownFileNote } from "./UnknownFileNote";

interface Props {
  expected?: KnownKind;
  path: string;
  onPath: (path: string) => void;
  kind: Query<FileKind>;
}

const TEXT: Record<KnownKind | "any", { prompt: string; hint: string; ext?: string; description: string }> = {
  any: { prompt: "Suelta aquí cualquier archivo de copysse", hint: "Conversaciones, skills o una cuenta: copysse mira qué contiene.",
    description: "El que exportaste en el otro equipo. copysse mira qué contiene, no cómo se llama." },
  account: { prompt: "Suelta aquí el archivo de tu cuenta", hint: "El que creaste en el otro equipo con Llevar → Cuenta.", ext: ".copysse-auth",
    description: "El archivo cifrado que creaste con Llevar → Cuenta. No necesitas navegador: solo el archivo y su frase de paso." },
  extensions: { prompt: "Suelta aquí el archivo de skills", hint: "El que creaste en el otro equipo con Llevar → Skills.", ext: ".copysse",
    description: "El paquete que creaste en el otro equipo con Llevar → Skills." },
  conversations: { prompt: "Suelta aquí el archivo de conversaciones", hint: "El que creaste en el otro equipo con Llevar → Conversaciones.", ext: ".copysse",
    description: "El paquete que creaste en el otro equipo con Llevar → Conversaciones." },
};

/** Apartado 1 de las pantallas de traer: soltar o elegir el archivo y qué contiene (por su contenido). */
export function FileSection({ expected, path, onPath, kind }: Props) {
  const t = TEXT[expected ?? "any"];
  const known = kind.data && isKnownKind(kind.data.kind) ? kind.data.kind : undefined;
  return (
    <FlowSection n={1} title="El archivo" status={known ? "done" : "active"} description={t.description}>
      <FileDrop path={path} onPath={onPath} ext={t.ext} pickTitle="Abrir archivo de copysse" big={!path} prompt={t.prompt} hint={t.hint}
        status={path ? fileStatus(kind) : undefined} />
      <UnknownFileNote path={path} kind={kind} />
      {expected && known && known !== expected && <OtherKindNote expected={expected} got={known} />}
    </FlowSection>
  );
}
