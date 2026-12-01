import { Search, Star } from "lucide-react";
import type { ExtKind } from "../../bridge/extTypes";
import { SelectField } from "../form/SelectField";
import { TextField } from "../form/TextField";
import { Segment, Segmented } from "../ui/segmented";
import { KIND_NAME, type ExtFilter } from "./extView";

const ALL = "__all";

interface Props {
  filter: ExtFilter;
  patch: (p: Partial<ExtFilter>) => void;
  /** Los tipos y herramientas que hay. */
  kinds: ExtKind[];
  tools: { id: string; name: string }[];
}

/** Buscar por nombre o descripción y filtrar por tipo, herramienta y favoritas. */
export function ExtFilters({ filter, patch, kinds, tools }: Props) {
  return (
    <div className="flex flex-wrap items-end gap-3">
      <TextField type="search" label="Buscar" value={filter.query} onChange={(query) => patch({ query })} placeholder="Nombre o descripción" icon={<Search />} className="min-w-52 flex-1" />
      <SelectField label="Tipo" value={filter.kind || ALL} onChange={(v) => patch({ kind: v === ALL ? "" : v as ExtKind })} className="w-44"
        options={[{ value: ALL, label: "Todos los tipos" }, ...kinds.map((k) => ({ value: k, label: KIND_NAME[k] }))]} />
      <SelectField label="Herramienta" value={filter.tool || ALL} onChange={(v) => patch({ tool: v === ALL ? "" : v })} className="w-44"
        options={[{ value: ALL, label: "Todas" }, ...tools.map((t) => ({ value: t.id, label: t.name }))]} />
      <Segmented label="Favoritas">
        <Segment active={filter.favorites} onClick={() => patch({ favorites: !filter.favorites })}><Star aria-hidden="true" /> Solo favoritas</Segment>
      </Segmented>
    </div>
  );
}
