import { ErrorNote } from "../../../components/ErrorNote";
import { FlowSection } from "../../../components/flow/FlowSection";
import { PasswordField } from "../../../components/form/PasswordField";
import { RadioCard, RadioGroup } from "../../../components/ui/radio-group";
import { KeyPicker } from "./KeyPicker";
import type { ConnectState } from "./useConnect";

/** Apartado 2: con una llave o con la contraseña del servidor. */
export function ConnectAuth({ n, s }: { n: number; s: ConnectState }) {
  const { form, patch } = s;
  return (
    <FlowSection n={n} title="Cómo entras" status="done" description="Lo mismo que usarías con ssh en una terminal.">
      <RadioGroup aria-label="Cómo entras" value={form.how} onValueChange={(v) => patch({ how: v === "password" ? "password" : "key" })} className="sm:grid-cols-2">
        <RadioCard value="key" title="Con una llave">La que ya usas con ssh en este equipo.</RadioCard>
        <RadioCard value="password" title="Con contraseña">No se guarda. Al entrar podrás dejar de necesitarla.</RadioCard>
      </RadioGroup>
      {form.how === "key" ? <KeyPicker value={form.identity} onChange={(identity) => patch({ identity })} />
        : <PasswordField label="Contraseña del servidor" inputRef={s.pass} hint="La de tu usuario allí. Viaja por ssh y copysse no la guarda." />}
      <ErrorNote message={s.noPassword && form.how === "password" ? "Falta la contraseña." : undefined} />
    </FlowSection>
  );
}
