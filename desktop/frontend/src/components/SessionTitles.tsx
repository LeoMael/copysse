import { formatSize, sessionTitle } from "../lib/format";

interface Props {
  sessions: { id: string; title: string; size: number }[];
  /** Cuántas se ven; el resto, «y N más». */
  shown: number;
  label?: string;
}

/** Las primeras conversaciones de una lista, con su tamaño (lo que se lleva o lo que trae un archivo). */
export function SessionTitles({ sessions, shown, label }: Props) {
  const rest = sessions.length - shown;
  return (
    <ul aria-label={label} className="flex flex-col divide-y divide-border rounded-md border border-border">
      {sessions.slice(0, shown).map((s) => (
        <li key={s.id} className="flex items-center justify-between gap-3 px-3 py-2 text-[0.8125rem]">
          <span className="truncate">{sessionTitle(s.title)}</span>
          <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{formatSize(s.size)}</span>
        </li>
      ))}
      {rest > 0 && <li className="px-3 py-2 text-xs text-muted-foreground">y {rest} más</li>}
    </ul>
  );
}
