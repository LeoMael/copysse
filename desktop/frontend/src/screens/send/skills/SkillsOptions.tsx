import { useBridge } from "../../../bridge/context";
import { SecretsField } from "../../../components/ext/SecretsField";
import { FlowSection } from "../../../components/flow/FlowSection";
import { CheckField } from "../../../components/form/CheckField";
import { PathField } from "../../../components/PathField";
import { baseName } from "../../../lib/format";
import type { SendSkillsState } from "./useSendSkills";

const SERVER_HINT = "Sin marcar, las que llevan posibles secretos no se suben.";
const PLAIN_HINT = "Sin marcar, las que llevan posibles secretos no se suben. Aquí irían sin cifrar: el servidor podría leerlos.";
const FILE_HINT = "Sin marcar, las que llevan posibles secretos en sus archivos no se guardan. Marcado, van sin cifrar: míralas antes.";

/** Lo que se decide según el destino: dónde se guarda el archivo o qué se sube, y los secretos (apagados). */
export function SkillsOptions({ n, s, file }: { n: number; s: SendSkillsState; file: boolean }) {
  const bridge = useBridge();
  const { form, patch, place } = s;
  const plain = place !== undefined && (place.plain || (place.kind === "loose" && s.loose.plain));
  return (
    <FlowSection n={n} title={file ? "Archivo y secretos" : "Qué más"} status={s.chosen.length > 0 ? "done" : "pending"}
      description={file ? "El archivo no va cifrado. Los secretos no van, salvo que lo marques abajo." : "Ya elegido lo habitual."}>
      {file ? (
        <PathField label="Archivo de skills" value={s.out} onChange={(out) => patch({ out })}
          onPick={() => bridge.SaveFile("Guardar skills", baseName(s.out) || "extensiones.copysse")} />
      ) : place?.kind !== "loose" && (
        <CheckField label="Subir también las que se separaron" checked={form.replace} onChange={(replace) => patch({ replace })}
          hint="La del servidor queda como versión anterior. Sin marcar, no se tocan." />
      )}
      <SecretsField checked={form.withSecrets} onChange={(withSecrets) => patch({ withSecrets })} hint={file ? FILE_HINT : plain ? PLAIN_HINT : SERVER_HINT} create={file ? s.pass : undefined} />
    </FlowSection>
  );
}
