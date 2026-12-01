import { FolderOpen } from "lucide-react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import { AccountPicker } from "../../components/account/AccountPicker";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import { useToasts } from "../../components/toasts/ToastProvider";
import { Button } from "../../components/ui/button";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { Skeleton } from "../../components/ui/skeleton";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { baseName, countText } from "../../lib/format";
import type { HandoffState } from "./useHandoffForm";

interface Props {
  n: number;
  choice: AccountChoice;
  s: HandoffState;
}

/**
 * Apartado 1: la cuenta de aquí y el proyecto. Por omisión, la carpeta de la conversación más reciente; las
 * carpetas recientes salen como opciones y «Elegir otra carpeta…» abre el diálogo del sistema.
 */
export function ProjectSection({ n, choice, s }: Props) {
  const bridge = useBridge();
  const toast = useToasts();
  const dirs = s.projects.map((p) => p.dir);
  const shown = s.project && !dirs.includes(s.project) ? [{ dir: s.project, count: s.chats.length }, ...s.projects] : s.projects;
  const pick = () => bridge.PickDir("Carpeta del proyecto").then((dir) => dir && s.patch({ project: dir, chat: "" }),
    (e: unknown) => toast("error", errorMessage(e)));
  return (
    <FlowSection n={n} title="Proyecto" status={s.project ? "done" : "active"}
      description="El proyecto en el que trabajas: el agente seguirá allí con tu código y la conversación.">
      <AccountPicker groups={choice.groups} value={choice.value} label="Cuenta de este equipo"
        onChange={(ref) => { choice.set(ref); s.patch({ project: "", chat: "" }); }} />
      <ErrorNote message={s.sessions.error} todo="vuelve a abrir esta pantalla; si sigue, mira el diagnóstico en Este equipo." />
      {s.sessions.loading && <div role="status" aria-label="Buscando tus proyectos…"><Skeleton className="h-16" /></div>}
      {shown.length > 0 && (
        <RadioGroup aria-label="Proyecto" value={s.project} onValueChange={(project) => s.patch({ project, chat: "" })}>
          {shown.map((p) => (
            <RadioCard key={p.dir} value={p.dir} title={baseName(p.dir)}>
              {p.dir} · {countText(p.count, "conversación", "conversaciones")}
            </RadioCard>
          ))}
        </RadioGroup>
      )}
      {!s.sessions.loading && shown.length === 0 && (
        <p className="text-[0.8125rem] text-muted-foreground">Esta cuenta aún no tiene conversaciones: elige la carpeta del proyecto.</p>
      )}
      <div><Button size="sm" onClick={pick}><FolderOpen aria-hidden="true" /> Elegir otra carpeta…</Button></div>
    </FlowSection>
  );
}
