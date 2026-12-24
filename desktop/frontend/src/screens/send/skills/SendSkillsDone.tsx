import type { ReactNode } from "react";
import { SavedFile } from "../../../components/flow/SavedFile";
import { LineList } from "../../../components/LineList";
import { SuccessPanel } from "../../../components/SuccessPanel";
import { Button } from "../../../components/ui/button";
import { countText } from "../../../lib/format";
import { readersText } from "../placeText";
import type { SendSkillsState } from "./useSendSkills";

export const FILE_NEXT: ReactNode[] = [
  "Copia el archivo al otro equipo (USB, correo…).",
  <>Abre copysse → <strong>Traer</strong> → <strong>De un archivo</strong>.</>,
  <>Suelta el archivo, elige en qué cuenta y pulsa <strong>Instalar</strong>.</>,
];

export const SERVER_NEXT: ReactNode[] = [
  <>En el otro equipo abre copysse → <strong>Traer</strong> → <strong>De mi servidor</strong> → <strong>Skills</strong>.</>,
  <>Marca las que quieras y pulsa <strong>Traer</strong>.</>,
];

interface Props {
  s: SendSkillsState;
  /** El servidor; sin él, un archivo. */
  server?: string;
  onHome: () => void;
  onSee: () => void;
  /** Seguir con las marcadas de otra cuenta. */
  onMore: () => void;
}

/** Terminado: qué se subió (o dónde quedó el archivo) y qué hacer en el otro equipo. Si quedan de otra cuenta, seguir. */
export function SendSkillsDone({ s, server, onHome, onSee, onMore }: Props) {
  const more = s.others.length;
  return (
    <SuccessPanel title={server ? `Subida a ${server} terminada` : "Archivo de skills listo"} nextTitle="En el otro equipo" next={server ? SERVER_NEXT : FILE_NEXT}
      description={s.place ? readersText(s.place, s.loose.plain) : "Guárdalo en un sitio de confianza."}
      actions={<>
        {more > 0 && <Button variant="primary" onClick={onMore}>Seguir con las de otra cuenta ({countText(more, "skill", "skills")})</Button>}
        <Button variant={more > 0 ? "secondary" : "primary"} onClick={onHome}>Volver al inicio</Button>
        {server && <Button onClick={onSee}>Ver en el servidor</Button>}
      </>}>
      {!server && <SavedFile path={s.out} />}
      <LineList lines={s.op.state.result} label="Resultado" />
    </SuccessPanel>
  );
}
