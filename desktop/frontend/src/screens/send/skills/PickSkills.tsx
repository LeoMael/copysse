import { Copy, Puzzle, Search, SearchX } from "lucide-react";
import { Callout } from "../../../components/Callout";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { ExtBadges } from "../../../components/ext/ExtBadges";
import { ExtCheckList } from "../../../components/ext/ExtCheckList";
import { codeText, extId } from "../../../components/ext/extView";
import { usePlaces } from "../../../components/ext/usePlaces";
import { FlowSection } from "../../../components/flow/FlowSection";
import { SelectField } from "../../../components/form/SelectField";
import { TextField } from "../../../components/form/TextField";
import { Button } from "../../../components/ui/button";
import { Skeleton } from "../../../components/ui/skeleton";
import { countText, formatSize } from "../../../lib/format";
import type { SendSkillsState } from "./useSendSkills";

function Notes({ s }: { s: SendSkillsState }) {
  const code = codeText(s.chosen);
  return (
    <>
      {s.others.length > 0 && <Callout>Se lleva lo de una sola cuenta cada vez: {countText(s.others.length, "skill marcada", "skills marcadas")} de otra cuenta irán aparte.</Callout>}
      {s.rejected.length > 0 && (
        <Callout tone="warn" title="No pueden ir a este destino">
          <ul>{s.rejected.map((r) => <li key={r.name}>{r.name}: {r.why}.</li>)}</ul>
        </Callout>
      )}
      {code && <Callout tone="warn">{code}. Allí se confirma antes de instalar.</Callout>}
    </>
  );
}

/** «Cuáles»: de qué cuenta y cuáles. Con `onCopy`, también se pueden copiar a otra cuenta de este equipo. */
export function PickSkills({ n, s, onCopy }: { n: number; s: SendSkillsState; onCopy?: () => void }) {
  const { place } = usePlaces();
  return (
    <FlowSection n={n} title="Cuáles" status={s.chosen.length > 0 ? "done" : "active"} description="Skills, comandos, agentes y reglas, de una cuenta cada vez.">
      <ErrorNote message={s.list.error} todo="vuelve a abrir esta pantalla; si sigue, mira Este equipo." />
      {s.list.loading && <div role="status" aria-label="Cargando skills…"><Skeleton className="h-40" /></div>}
      {s.list.data && !s.source && <EmptyState bare icon={<Puzzle />} title="No hay skills tuyas que llevar." />}
      {s.source && (
        <>
          <div className="grid gap-3 sm:grid-cols-2">
            <SelectField label="De qué cuenta" value={s.source.key} onChange={s.setSource} options={s.sources.map((x) => ({ value: x.key, label: place(x) }))} />
            <TextField type="search" label="Buscar skills" value={s.form.query} onChange={(query) => s.patch({ query })} placeholder="Nombre o descripción" icon={<Search />} />
          </div>
          {s.visible.length === 0 ? <EmptyState bare icon={<SearchX />} title="Ninguna coincide con la búsqueda." /> : (
            <ExtCheckList label="Skills" selected={s.ids} onChange={s.setIds} rows={s.visible.map((x) => ({ id: extId(x), name: x.name, size: x.size > 0 ? formatSize(x.size) : "",
              description: x.description, badges: <ExtBadges kind={x.kind} runsCode={x.runsCode} plugin={x.plugin} secrets={x.hasSecrets} /> }))} />
          )}
        </>
      )}
      <Notes s={s} />
      {onCopy && <Button size="sm" variant="link" className="w-fit px-0" disabled={s.chosen.length === 0} onClick={onCopy}><Copy aria-hidden="true" /> Copiar a otra cuenta de este equipo…</Button>}
    </FlowSection>
  );
}
