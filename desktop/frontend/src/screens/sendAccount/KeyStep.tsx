import { CircleCheck } from "lucide-react";
import type { TokenSetup } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import { OpDialog } from "../../components/op/OpDialog";
import { Skeleton } from "../../components/ui/skeleton";
import { useOperation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import { KeyMethods } from "./KeyMethods";
import { useCancelOnLeave } from "./useCancelOnLeave";

interface Props {
  n: number;
  setup: Query<TokenSetup>;
  tool: string;
  account: string;
  who: string;
}

/**
 * «Crear la llave» (solo con «Llave de acceso»): si ya hay una guardada, el apartado sale hecho y plegado.
 * El diálogo del método manual vive aquí, fuera del apartado: sigue abierto con su resultado aunque la
 * llave ya esté guardada.
 */
export function KeyStep({ n, setup, tool, account, who }: Props) {
  const auto = useOperation();
  const manual = useOperation();
  useCancelOnLeave(auto);
  const saved = setup.data?.hasToken === true || auto.state.phase === "done";
  const summary = <span className="flex items-center gap-1.5 font-medium text-success"><CircleCheck className="size-4" aria-hidden="true" />Llave guardada.</span>;
  return (
    <>
      <FlowSection n={n} title="Crear la llave" status={saved ? "done" : "active"} open={!saved} summary={summary}
        description="Una sola vez: la llave queda guardada en este equipo y después se lleva en el archivo.">
        {setup.error ? <ErrorNote message={setup.error} todo="mira el diagnóstico en Este equipo y vuelve a intentarlo." />
          : setup.data ? <KeyMethods setup={setup.data} tool={tool} account={account} who={who} auto={auto} manual={manual} />
          : <div role="status" aria-label="Cargando…"><Skeleton className="h-24" /></div>}
      </FlowSection>
      <OpDialog title="Guardar la llave" op={manual} inlineError />
    </>
  );
}
