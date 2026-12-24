import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import { PassphrasePair } from "../../components/flow/PassphrasePair";
import { TextField } from "../../components/form/TextField";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import type { LooseState } from "./useLoose";

const NOTE = "Invéntala para esto y dásela a quien lo vaya a bajar. copysse no la guarda.";

/** El nombre de algo suelto: lo único suyo que se lee en el servidor si va con frase. */
export function LooseLabel({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return <TextField label="Nombre (opcional)" value={value} onChange={onChange} placeholder="para el portátil" hint="Para reconocerlo al bajarlo. Se ve en el servidor aunque vaya con frase." />;
}

/** Cómo va lo suelto: con una frase suya o libre. */
export function LooseSection({ n, s, count, server }: { n: number; s: LooseState; count: number; server: string }) {
  return (
    <FlowSection n={n} title="Cómo va lo suelto" status={s.missing ? "active" : "done"} description="Fuera de tus workspaces: lo baja cualquier equipo que entre en el servidor, con su frase o sin ella.">
      <RadioGroup aria-label="Cómo va lo suelto" value={s.plain ? "plain" : "phrase"} onValueChange={(v) => s.setPlain(v === "plain")}>
        <RadioCard value="phrase" title="Con una frase" recommended>Va cifrado con ella. En {server} solo se ve qué es, su nombre, su fecha y su tamaño.</RadioCard>
        <RadioCard value="plain" title="Libre, sin cifrar" tone="warn">Sin frase: quien administre {server}, o entre con ese usuario, puede leerlo entero. Lo confirmarás antes.</RadioCard>
      </RadioGroup>
      {!s.plain && <PassphrasePair first={s.phrase.p1} second={s.phrase.p2} onChange={s.phrase.onPassphrase} label="Frase de lo suelto" note={NOTE} />}
      <ErrorNote message={(!s.plain && s.phrase.error) || undefined} todo="revisa los dos campos: lo que escribiste sigue ahí." />
      {count <= 1 && <LooseLabel value={s.label} onChange={s.setLabel} />}
    </FlowSection>
  );
}
