import { Search } from "lucide-react";
import type { Session } from "../../bridge/types";
import { AccountPicker } from "../../components/account/AccountPicker";
import { SelectField } from "../../components/form/SelectField";
import { TextField } from "../../components/form/TextField";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { baseName } from "../../lib/format";
import { projectsOf, type ChatsForm } from "./chatsForm";

const ALL = "__all";

interface Props {
  choice: AccountChoice;
  form: ChatsForm;
  patch: (p: Partial<ChatsForm>) => void;
  /** Todas las conversaciones de la cuenta (para la lista de proyectos). */
  items: Session[];
}

/** De qué cuenta y, si quieres, de qué proyecto; y un buscador por título o carpeta. */
export function ChatFilters({ choice, form, patch, items }: Props) {
  return (
    <div className="grid gap-3 sm:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
      <AccountPicker groups={choice.groups} value={choice.value} onChange={choice.set} className="sm:col-span-2" />
      <SelectField label="Proyecto" value={form.project || ALL} onChange={(v) => patch({ project: v === ALL ? "" : v })}
        options={[{ value: ALL, label: "Todos los proyectos" }, ...projectsOf(items).map((p) => ({ value: p, label: baseName(p), hint: p }))]} />
      <TextField type="search" label="Buscar" value={form.query} onChange={(query) => patch({ query })} placeholder="Título o carpeta" icon={<Search />} />
    </div>
  );
}
