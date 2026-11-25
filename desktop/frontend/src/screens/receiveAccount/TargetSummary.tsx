import { AccountChip } from "../../components/account/AccountChip";
import { Badge } from "../../components/ui/badge";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { findOption } from "../../lib/accountChoice";
import { SOURCE_WORD, type Source, type Target } from "./TargetSection";

/** El destino elegido, con el apartado plegado: «Según el archivo» (recomendado) o la cuenta elegida. */
export function TargetSummary({ target, choice, source = "file" }: { target: Target; choice: AccountChoice; source?: Source }) {
  if (target === "pick") return <p className="font-medium text-foreground">{findOption(choice.groups, choice.value)?.label ?? "Elegir la cuenta"}</p>;
  const word = SOURCE_WORD[source];
  return (
    <div className="flex flex-col gap-0.5">
      <p className="flex items-center gap-2 font-medium text-foreground">Según {word} <Badge tone="accent">Recomendado</Badge></p>
      <p>La cuenta que dice {word} o, si aquí no existe, la principal. Si ya tiene sesión, te preguntará antes.</p>
    </div>
  );
}

/** El destino en pocas palabras (panel «Resumen»): «Según el archivo» o la cuenta elegida, con su icono. */
export function TargetSummaryShort({ target, choice, source = "file" }: { target: Target; choice: AccountChoice; source?: Source }) {
  const label = findOption(choice.groups, choice.value)?.label;
  if (target === "pick" && label && choice.tool) return <AccountChip label={label} tool={choice.tool} />;
  return <>{target === "pick" ? "Elegir la cuenta" : `Según ${SOURCE_WORD[source]}`}</>;
}
