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
      {e.kept && <p className="text-sm leading-6">Ya lo trajiste antes y el servidor se quedó como estaba: ahora se trae lo que haya cambiado allí desde entonces y se limpia.</p>}
      <p className="text-[0.8125rem] text-muted-foreground">
        Si la memoria del proyecto trae algo nuevo del servidor, te lo preguntamos aparte: puede traer instrucciones que se cargarían en tus conversaciones.
      </p>
      {e.lastActivity && <p className="text-[0.8125rem] text-muted-foreground">Última actividad del agente: {formatRelative(e.lastActivity)}.</p>}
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
      <CheckField label="Dejar la carpeta de trabajo en el servidor" checked={s.options.keepRemote}
        onChange={(keepRemote) => s.patch({ keepRemote, ...(keepRemote ? { keepAuth: false } : {}) })}
        hint="El servidor se queda como está (también la conversación, en claro). El trabajo sigue en Inicio → Trabajando en tu servidor: tráelo otra vez para traer lo nuevo y limpiarlo." />
      {e.auth === "token" && (
        <CheckField label="Dejar mi llave de acceso en la cuenta del servidor" checked={s.options.keepAuth} disabled={s.options.keepRemote}
          onChange={(keepAuth) => s.patch({ keepAuth })}
          hint="Riesgo: la llave dura un año y quien entre en esa cuenta del servidor podrá usarla hasta que la quites de ella allí. Te lo preguntaremos como acción con riesgo." />
      )}
    </FlowSection>
  );
}
