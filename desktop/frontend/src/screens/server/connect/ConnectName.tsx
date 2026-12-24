import { FlowSection } from "../../../components/flow/FlowSection";
import { TextField } from "../../../components/form/TextField";
import type { ConnectState } from "./useConnect";

/** Apartado 3: cómo se llamará aquí (ya propuesto). */
export function ConnectName({ n, s }: { n: number; s: ConnectState }) {
  return (
    <FlowSection n={n} title="Su nombre en copysse" status={s.name ? "done" : "pending"}>
      <TextField label="Nombre (opcional)" value={s.form.name} onChange={(name) => s.patch({ name })} placeholder={s.name}
        hint="Solo en este equipo, para distinguirlo si tienes varios. Minúsculas, números y guiones." />
    </FlowSection>
  );
}
