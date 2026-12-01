import { Search } from "lucide-react";
import type { LocalChat } from "../../../bridge/chatTypes";
import { SelectField, type Option } from "../../../components/form/SelectField";
import { TextField } from "../../../components/form/TextField";
import { useAllAccounts, useTools } from "../../../hooks/queries";
import { accountOptions, projectOptions, statusOptions, type ChatFilter, type ChatOrder } from "./chatRows";
import type { ChatStatusId } from "./chatStatus";

const ALL = "__all";

const AGES: Option[] = [
  { value: "0", label: "Cualquiera" }, { value: "7", label: "Más de 7 días sin usar" }, { value: "30", label: "Más de 30 días sin usar" },
  { value: "90", label: "Más de 90 días sin usar" }, { value: "365", label: "Más de un año sin usar" },
];
const ORDERS: { value: ChatOrder; label: string }[] = [
  { value: "used", label: "Último uso" }, { value: "size", label: "Tamaño" }, { value: "messages", label: "Mensajes" }, { value: "created", label: "Creación" },
];

interface Props {
  chats: LocalChat[];
  filter: ChatFilter;
  patch: (p: Partial<ChatFilter>) => void;
}

/** Buscar, filtrar y ordenar. */
export function ChatToolbar({ chats, filter, patch }: Props) {
  const tools = useTools().data;
  const accounts = useAllAccounts().data;
  const all = (label: string, options: Option[]): Option[] => [{ value: ALL, label }, ...options];
  const chosen = (v: string) => (v === ALL ? "" : v);
  return (
    <div role="search" aria-label="Buscar y filtrar conversaciones" className="grid grid-cols-2 gap-3 @xl:grid-cols-6 @4xl:grid-cols-[minmax(0,1.6fr)_repeat(5,minmax(0,1fr))]">
      <TextField type="search" label="Buscar" value={filter.query} onChange={(query) => patch({ query })} placeholder="Título o carpeta" icon={<Search />} className="col-span-2 @4xl:col-span-1" />
      <SelectField label="Cuenta" value={filter.account || ALL} onChange={(v) => patch({ account: chosen(v) })} options={all("Todas", accountOptions(chats, tools, accounts))} className="@xl:col-span-2 @4xl:col-span-1" />
      <SelectField label="Proyecto" value={filter.project || ALL} onChange={(v) => patch({ project: chosen(v) })} options={all("Todos", projectOptions(chats))} className="@xl:col-span-2 @4xl:col-span-1" />
      <SelectField label="Estado" value={filter.status || ALL} onChange={(v) => patch({ status: chosen(v) as ChatStatusId | "" })} options={all("Todos", statusOptions(chats))} className="@xl:col-span-2 @4xl:col-span-1" />
      <SelectField label="Antigüedad" value={String(filter.days)} onChange={(v) => patch({ days: Number(v) })} options={AGES} className="@xl:col-span-2 @4xl:col-span-1" />
      <SelectField label="Ordenar por" value={filter.order} onChange={(v) => patch({ order: v as ChatOrder })} options={ORDERS} className="@xl:col-span-2 @4xl:col-span-1" />
    </div>
  );
}
