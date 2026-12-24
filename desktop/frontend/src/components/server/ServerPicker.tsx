import { Check, ChevronDown, Plus, Server as ServerIcon, Trash2, Unplug } from "lucide-react";
import type { Server } from "../../bridge/serverTypes";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "../ui/dropdown-menu";
import type { LinkState } from "./linkState";

interface Props {
  servers: Server[];
  current: Server;
  state: LinkState;
  onSelect: (name: string) => void;
  onConnect: () => void;
  onDisconnect: () => void;
  onForget: () => void;
}

/** Qué servidor se mira y cómo está; dentro, los demás, conectar otro, desconectar y olvidar. */
export function ServerPicker({ servers, current, state, onSelect, onConnect, onDisconnect, onForget }: Props) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button aria-label={`Servidor ${current.name}, ${state.label}: cambiar u opciones`} className="h-auto min-h-9 max-w-full py-1.5">
          <ServerIcon aria-hidden="true" />
          <span className="flex min-w-0 flex-col items-start text-left leading-4">
            <span className="font-medium">{current.name}</span>
            <span className="max-w-60 truncate text-xs font-normal text-muted-foreground">{current.target}</span>
          </span>
          <Badge tone={state.tone}>{state.label}</Badge>
          <ChevronDown aria-hidden="true" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent className="min-w-64">
        {servers.map((s) => (
          <DropdownMenuItem key={s.name} onSelect={() => { if (s.name !== current.name) onSelect(s.name); }}>
            {s.name === current.name ? <Check aria-hidden="true" /> : <ServerIcon aria-hidden="true" />}
            <span className="flex min-w-0 flex-col"><span>{s.name}</span><span className="truncate text-xs text-muted-foreground">{s.target}</span></span>
          </DropdownMenuItem>
        ))}
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={onConnect}><Plus aria-hidden="true" /> Conectar otro…</DropdownMenuItem>
        <DropdownMenuItem disabled={state.kind === "closed"} onSelect={onDisconnect}><Unplug aria-hidden="true" /> Desconectar</DropdownMenuItem>
        <DropdownMenuItem tone="danger" onSelect={onForget}><Trash2 aria-hidden="true" /> Olvidar…</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
