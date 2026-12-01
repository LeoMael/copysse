import type { TrashEmptyInfo } from "../../bridge/chatTypes";
import { formatSize, sessionTitle } from "../../lib/format";

/** Vaciar la papelera (trash_empty): lo que se borra para siempre y lo que se libera. */
export function TrashDetails({ trash }: { trash: TrashEmptyInfo }) {
  return (
    <div role="group" aria-label="Qué se borra para siempre" className="flex flex-col gap-1.5 text-[0.8125rem]">
      <ul className="flex max-h-40 flex-col gap-0.5 overflow-y-auto pl-4">
        {trash.titles.map((t, i) => <li key={i} className="list-disc font-medium">«{sessionTitle(t)}»</li>)}
      </ul>
      <p className="text-muted-foreground">Se liberan {formatSize(trash.size)} en este equipo. Lo que haya en tu servidor no se toca.</p>
    </div>
  );
}
