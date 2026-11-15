import { CircleCheck, ShieldAlert, Wrench } from "lucide-react";
import { useState } from "react";
import type { SetupItem } from "../../bridge/setupTypes";
import { Callout } from "../../components/Callout";
import { ErrorNote } from "../../components/ErrorNote";
import { CheckField } from "../../components/fields";
import { OpDialog } from "../../components/op/OpDialog";
import { Page, PageHeader } from "../../components/shell/PageHeader";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { Card, CardFooter } from "../../components/ui/card";
import { Skeleton } from "../../components/ui/skeleton";
import { useSetupPlan } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import type { WizardProps } from "../types";
import { setupReady } from "./SetupNotice";
import { SetupReady } from "./SetupReady";

function ItemRow({ s, checked, onToggle }: { s: SetupItem; checked: boolean; onToggle: (on: boolean) => void }) {
  return (
    <li className="px-5 py-4">
      <CheckField checked={!s.blocked && checked} disabled={s.blocked !== ""} onChange={onToggle}
        label={<span className="inline-flex flex-wrap items-center gap-2">{s.title}{s.needsAdmin && <Badge tone="warn"><ShieldAlert aria-hidden="true" />administrador</Badge>}</span>}
        hint={s.blocked ? `${s.detail} No se puede hacer desde aquí: ${s.blocked}` : s.detail} />
    </li>
  );
}

/**
 * Preparar este equipo: todo lo necesario a la vista y elegido al principio, con una sola confirmación
 * (StartSetup). Lo bloqueado (p. ej., por una política de la empresa) se muestra deshabilitado y explicado.
 */
export function SetupScreen({ onNavigate }: WizardProps) {
  const plan = useSetupPlan();
  const op = useOperation();
  // null = lo recomendado (lo que hace falta).
  const [picked, setPicked] = useState<string[] | null>(null);
  const items = plan.data ?? [];
  const usable = items.filter((s) => !s.blocked);
  const chosen = (picked ?? usable.filter((s) => s.needed).map((s) => s.id)).filter((id) => usable.some((s) => s.id === id));
  const toggle = (id: string, on: boolean) => setPicked(on ? [...chosen, id] : chosen.filter((x) => x !== id));
  const admin = usable.some((s) => s.needsAdmin && chosen.includes(s.id));
  // Listo: no falta nada, ni lo bloqueado. Sin lista ni "Preparar": solo lo que ya está y volver a Inicio.
  const ready = plan.data !== undefined && setupReady(items) && op.state.phase === "idle";
  // Lo que se puede hacer desde aquí ya está hecho, pero queda algo bloqueado.
  const onlyBlocked = plan.data !== undefined && !ready && usable.every((s) => !s.needed);
  return (
    <Page>
      <PageHeader title="Preparar este equipo" description={ready ? "Todo lo que copysse necesita aquí ya está hecho."
        : "Todo lo que copysse puede necesitar aquí. Elige y pulsa Preparar: se confirma una sola vez."} />
      <div className="flex flex-col gap-4">
        <ErrorNote message={plan.error} />
        {plan.loading && <Skeleton className="h-56" role="status" aria-label="Cargando…" />}
        {ready && <SetupReady items={items} onHome={() => onNavigate({ screen: "home" })} />}
        {onlyBlocked && <Callout tone="ok" role="status" plain><p className="flex items-center gap-2 font-medium"><CircleCheck className="size-4 text-success" aria-hidden="true" />Ya está hecho todo lo que se puede hacer desde aquí.</p></Callout>}
        {plan.data && !ready && (
          <Card>
            <fieldset>
              <legend className="sr-only">Qué preparar</legend>
              <ul className="divide-y divide-border">{items.map((s) => <ItemRow key={s.id} s={s} checked={chosen.includes(s.id)} onToggle={(on) => toggle(s.id, on)} />)}</ul>
            </fieldset>
            <CardFooter>
              <p className="mr-auto text-xs text-muted-foreground" role="status">
                {admin ? "Lo marcado con «administrador» pide permisos una sola vez, al principio." : "Nada de esto necesita permisos de administrador."}
              </p>
              <Button onClick={() => onNavigate({ screen: "home" })}>Ahora no</Button>
              <Button variant="primary" disabled={chosen.length === 0 || op.state.phase !== "idle"} onClick={() => void op.run((b) => b.StartSetup(chosen))}>
                <Wrench aria-hidden="true" /> Preparar
              </Button>
            </CardFooter>
          </Card>
        )}
      </div>
      <OpDialog title="Preparar este equipo" op={op} onClosed={() => setPicked(null)} />
    </Page>
  );
}
