import { Server } from "lucide-react";
import { Callout } from "../../components/Callout";
import { FlowSection } from "../../components/flow/FlowSection";
import { SelectField } from "../../components/form/SelectField";
import { Button } from "../../components/ui/button";
import type { Navigate } from "../types";
import type { HandoffState } from "./useHandoffForm";

/**
 * Apartado 3: tu servidor. Con uno solo, se muestra; con varios, se elige. Sin ninguno, lleva a prepararlo: el
 * agente necesita un sitio donde seguir.
 */
export function ServerSection({ n, s, onNavigate }: { n: number; s: HandoffState; onNavigate: Navigate }) {
  const list = s.servers ?? [];
  const current = list.find((x) => x.name === s.server);
  return (
    <FlowSection n={n} title="Servidor" status={s.server ? "done" : "active"}
      description="Dónde seguirá el agente: en tu servidor, con el usuario de copysse, dentro de una sesión de tmux.">
      {s.servers && list.length === 0 && (
        <Callout tone="warn" title="Aún no tienes servidor">
          <p>Prepáralo una vez y vuelve aquí: copysse crea en él un usuario propio, sin contraseña ni sudo.</p>
          <div><Button size="sm" onClick={() => onNavigate({ screen: "server" })}><Server aria-hidden="true" /> Preparar mi servidor</Button></div>
        </Callout>
      )}
      {list.length > 1 && (
        <SelectField label="Servidor" value={s.server} onChange={(server) => s.patch({ server, replace: false })}
          options={list.map((x) => ({ value: x.name, label: x.name, hint: x.target }))} />
      )}
      {list.length === 1 && current && (
        <p className="text-sm"><span className="font-medium">{current.name}</span>
          <span className="text-muted-foreground"> · copysse entra como {current.target}</span></p>
      )}
    </FlowSection>
  );
}
