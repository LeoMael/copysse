import { FolderOpen, Lock, LockOpen } from "lucide-react";
import type { Workspace } from "../../../bridge/workspaceTypes";
import { Button } from "../../../components/ui/button";
import { spaceState, spaceText } from "../../../lib/workspaces";

/** Los workspaces en una línea cada uno, con «Abrir con tu frase» en los que aquí aún no se abrieron. */
export function SummaryWorkspaces({ list, onOpen }: { list: Workspace[]; onOpen: (name: string) => void }) {
  if (list.length === 0) return <p className="text-muted-foreground">Aún no hay ninguno: crea el primero para guardar lo tuyo.</p>;
  return (
    <ul aria-label="Workspaces" className="flex flex-col divide-y divide-border">
      {list.map((w) => {
        const Icon = w.encrypted ? Lock : LockOpen;
        return (
          <li key={w.name} className="flex flex-wrap items-center gap-x-2.5 gap-y-1 py-2 first:pt-0 last:pb-0">
            <Icon aria-hidden="true" className="size-3.5 text-muted-foreground" />
            <span className="font-medium">{w.name}</span>
            <span className="text-muted-foreground">{spaceText(w)}</span>
            {spaceState(w) === "locked" && (
              <Button size="sm" className="ml-auto" onClick={() => onOpen(w.name)} aria-label={`Abrir «${w.name}» con tu frase`}><FolderOpen aria-hidden="true" /> Abrir con tu frase…</Button>
            )}
          </li>
        );
      })}
    </ul>
  );
}
