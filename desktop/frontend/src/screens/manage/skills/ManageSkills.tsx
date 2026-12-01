import { List, Puzzle, SearchX, Table2, Trash2 } from "lucide-react";
import { useState } from "react";
import type { ExtItem, ExtKind } from "../../../bridge/extTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { ExtFilters } from "../../../components/ext/ExtFilters";
import { KIND_NAME, matchesExt, NO_FILTER, sortExts } from "../../../components/ext/extView";
import { usePlaces } from "../../../components/ext/usePlaces";
import { LineList } from "../../../components/LineList";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { Button } from "../../../components/ui/button";
import { Segment, Segmented } from "../../../components/ui/segmented";
import { Skeleton } from "../../../components/ui/skeleton";
import { useExtList, useExtMatrix, useExtTrash } from "../../../hooks/extQueries";
import type { ScreenProps } from "../../types";
import { SkillsList } from "./SkillsList";
import { SkillsMatrix } from "./SkillsMatrix";
import { SkillsNotes } from "./SkillsNotes";
import { SkillsTrash } from "./SkillsTrash";

type View = "list" | "matrix" | "trash";

const KINDS = Object.keys(KIND_NAME) as ExtKind[];

/** Gestión → Skills: las de Claude Code, Codex y Antigravity; en lista, comparadas entre cuentas, y la papelera. */
export function ManageSkills({ tool, onNavigate }: ScreenProps) {
  const list = useExtList();
  const matrix = useExtMatrix();
  const trash = useExtTrash();
  const places = usePlaces();
  const [view, setView] = useState<View>("list");
  const [filter, setFilter] = useState({ ...NO_FILTER, tool: tool ?? "" });
  const items = list.data?.items;
  const shown = sortExts((items ?? []).filter((x) => matchesExt(x, filter)));
  const reload = { fetching: list.fetching || matrix.fetching, reload: () => { list.reload(); matrix.reload(); trash.reload(); } };
  const tools = [...new Set((items ?? []).map((x) => x.tool))].map((id) => ({ id, name: places.tool(id) }));
  const trashed = trash.data?.entries.length ?? 0;
  return (
    <div className="flex flex-col gap-4 fill:min-h-0 fill:flex-1">
      <PanelBar text="Skills, comandos, agentes y reglas de todas tus cuentas. Los MCP y los plugins todavía no se ven aquí.">
        <Segmented label="Cómo verlas">
          <Segment active={view === "list"} onClick={() => setView("list")}><List aria-hidden="true" /> Lista</Segment>
          <Segment active={view === "matrix"} onClick={() => setView("matrix")}><Table2 aria-hidden="true" /> Comparar cuentas</Segment>
          <Segment active={view === "trash"} onClick={() => setView("trash")}><Trash2 aria-hidden="true" /> Papelera{trashed > 0 && ` (${trashed})`}</Segment>
        </Segmented>
        <ReloadButton query={reload} label="Volver a mirar" />
      </PanelBar>
      {view === "trash" ? <SkillsTrash trash={trash} /> : (
        <>
          <ErrorNote message={list.error} todo="pulsa «Volver a mirar»; si sigue, mira Este equipo." />
          <LineList lines={list.data?.warnings ?? []} label="Avisos" />
          {list.loading && <div role="status" aria-label="Cargando skills…" className="flex flex-col gap-3"><Skeleton className="h-9" /><Skeleton className="h-64" /></div>}
          {items?.length === 0 && <EmptyState icon={<Puzzle />} title="Aún no hay skills en tus cuentas." />}
          {items && items.length > 0 && (
            <>
              <ExtFilters filter={filter} patch={(p) => setFilter((f) => ({ ...f, ...p }))} kinds={KINDS.filter((k) => items.some((x) => x.kind === k))} tools={tools} />
              <Shown view={view} items={items} shown={shown} matrix={matrix} onAll={() => setFilter(NO_FILTER)} onNavigate={onNavigate} />
            </>
          )}
          <SkillsNotes items={items ?? []} />
        </>
      )}
    </div>
  );
}

interface ShownProps extends Pick<ScreenProps, "onNavigate"> {
  view: View;
  items: ExtItem[];
  shown: ExtItem[];
  matrix: ReturnType<typeof useExtMatrix>;
  onAll: () => void;
}

function Shown({ view, items, shown, matrix, onAll, onNavigate }: ShownProps) {
  if (shown.length === 0) return <EmptyState icon={<SearchX />} title="Ninguna coincide." action={<Button onClick={onAll}>Ver todas</Button>} />;
  if (view === "matrix") return <SkillsMatrix matrix={matrix} shown={shown} />;
  return <SkillsList items={items} shown={shown} matrix={matrix.data} onNavigate={onNavigate} />;
}
