import { CommandBox } from "../../../components/CommandBox";
import { FlowSection } from "../../../components/flow/FlowSection";
import { CheckField } from "../../../components/form/CheckField";
import { formatRelative, plural, sessionTitle } from "../../../lib/format";
import type { HandoffBackState } from "./useHandoffBack";

/** Apartado 1: lo que va a pasar, en llano (lo mismo que dirá el plan del backend). */
export function BackPlanSection({ s }: { s: HandoffBackState }) {
  const e = s.entry!;
  const changes = `${e.changes} ${plural(e.changes, "cambio", "cambios")}`;
  return (
    <FlowSection n={1} title="Lo que va a pasar" status="done"
      description={<>Proyecto <strong className="font-medium text-foreground">{e.project}</strong> en {e.server}: {e.stateLabel}.</>}>
      <p className="text-sm leading-6">
        Se traen {changes} y la conversación «{sessionTitle(e.title)}». Lo que cambiaste aquí se conserva; si los dos tocasteis lo mismo, lo
        marcamos en el archivo para que elijas. Los cambios quedan sin commit, para que los revises.
      </p>
      {e.lastActivity && <p className="text-[13px] text-muted-foreground">Última actividad del agente: {formatRelative(e.lastActivity)}.</p>}
    </FlowSection>
  );
}

/** Apartado 2: si el agente sigue trabajando, cerrarlo cuando termine su respuesta (o verlo y cerrarlo tú). */
export function BackStopSection({ s }: { s: HandoffBackState }) {
  const e = s.entry!;
  const running = e.state === "running" && !e.returned;
  return (
    <FlowSection n={2} title="El agente" status={s.mustStop ? "active" : "done"}
      description={running ? "Sigue trabajando en el servidor: solo se trae cuando está parado." : "Ya no está trabajando: se puede traer."}>
      {running && <>
        <CheckField label="Cerrar el agente si sigue trabajando" checked={s.options.stop} onChange={(stop) => s.patch({ stop })}
          hint="copysse espera a que lleve un rato sin actividad (que termine su respuesta) y lo cierra. Si prefieres hacerlo tú, míralo con este comando:" />
        {e.attach && <CommandBox command={e.attach} label="Comando para ver el agente" />}
      </>}
    </FlowSection>
  );
}

/** Apartado 3: qué queda en el servidor. Por omisión, nada: la carpeta, la conversación y la llave se borran. */
export function BackKeepSection({ s }: { s: HandoffBackState }) {
  const e = s.entry!;
  return (
    <FlowSection n={3} title="Qué queda en el servidor" status="done"
      description="Por omisión, al traerlo se borran del servidor la carpeta de trabajo, la conversación y la llave: allí estaban en claro.">
      <CheckField label="Dejar la carpeta de trabajo en el servidor" checked={s.options.keepRemote} onChange={(keepRemote) => s.patch({ keepRemote })}
        hint="El servidor se queda como está (también la conversación). Úsalo si quieres seguir mirándolo allí." />
      {e.auth === "token" && (
        <CheckField label="Dejar mi llave de acceso en la cuenta del servidor" checked={s.options.keepAuth} onChange={(keepAuth) => s.patch({ keepAuth })}
          hint="Para usar la herramienta allí más adelante sin volver a llevarla. Quien entre como el usuario de copysse podrá usarla." />
      )}
    </FlowSection>
  );
}
