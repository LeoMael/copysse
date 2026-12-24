import { SectionHeader } from "../../../components/shell/SectionHeader";
import { LooseItems } from "../../../components/workspace/LooseItems";

/** Lo que no está en ningún workspace: cada cosa con su frase o libre. */
export function LooseSection({ server }: { server: string }) {
  return (
    <section aria-label="Suelto" className="flex flex-col gap-3">
      <SectionHeader title="Suelto" description="Fuera de los workspaces: cada cosa con su propia frase o sin cifrar." />
      <LooseItems server={server} removable />
    </section>
  );
}
