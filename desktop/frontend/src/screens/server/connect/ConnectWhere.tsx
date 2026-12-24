import { FlowSection } from "../../../components/flow/FlowSection";
import { TextField } from "../../../components/form/TextField";
import { Button } from "../../../components/ui/button";
import { useSSHHosts } from "../../../hooks/spaceQueries";
import type { ConnectState } from "./useConnect";

/** Los alias de ~/.ssh/config: pulsar uno lo rellena todo. Los que copysse ya tiene no se vuelven a conectar. */
function HostButtons({ s }: { s: ConnectState }) {
  const hosts = useSSHHosts().data ?? [];
  if (hosts.length === 0) return null;
  return (
    <div role="group" aria-label="De tu configuración de ssh" className="flex flex-col gap-1.5">
      <p className="text-[0.8125rem] text-muted-foreground">De tu configuración de ssh (~/.ssh/config):</p>
      <div className="flex flex-wrap gap-2">
        {hosts.map((h) => (
          <Button key={h.alias} size="sm" aria-pressed={s.form.alias === h.alias} disabled={h.registered !== ""} onClick={() => s.pickHost(h)}
            className="h-auto min-h-8 py-1 aria-pressed:border-primary aria-pressed:bg-primary-soft">
            <span className="font-medium">{h.alias}</span>{" "}
            <span className="font-normal text-muted-foreground">{h.registered ? "ya está en copysse" : h.resolved && `${h.user}@${h.host}`}</span>
          </Button>
        ))}
      </div>
    </div>
  );
}

/** Apartado 1: el equipo, el usuario y el puerto. */
export function ConnectWhere({ n, s }: { n: number; s: ConnectState }) {
  const { form, patch } = s;
  return (
    <FlowSection n={n} title="Dónde está" status={s.target ? "done" : "active"} description="Tu servidor SSH: un VPS, un NAS, el ordenador de casa…">
      <HostButtons s={s} />
      <div className="flex flex-wrap gap-3">
        <TextField label="Equipo" value={form.host} onChange={(host) => patch({ host })} placeholder="vps.example.com" hint="Su nombre o su dirección IP." className="min-w-52 flex-[3]" />
        <TextField label="Puerto" value={form.port} onChange={(port) => patch({ port })} placeholder="22" className="w-24" />
      </div>
      <TextField label="Usuario" value={form.user} onChange={(user) => patch({ user })} placeholder="mael" hint="Con el que entras por ssh. Mejor uno que no sea root ni tenga sudo." />
    </FlowSection>
  );
}
