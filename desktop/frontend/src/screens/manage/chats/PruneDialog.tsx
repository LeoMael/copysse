import { useState } from "react";
import type { ChatListReq, LocalChat } from "../../../bridge/chatTypes";
import { Callout } from "../../../components/Callout";
import { SelectField } from "../../../components/form/SelectField";
import { Button } from "../../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../../components/ui/dialog";
import { ALL_CHATS } from "../../../hooks/chatQueries";
import { useAllAccounts, useTools } from "../../../hooks/queries";
import { conversationsText, plural } from "../../../lib/format";
import { accountOptions, canTrash, matches, NO_FILTER, projectOptions, totalSize } from "./chatRows";

const ALL = "__all";
const DAYS = [30, 60, 90, 180, 365].map((d) => ({ value: String(d), label: d === 365 ? "1 año" : `${d} días` }));

interface Props {
  chats: LocalChat[];
  /** La cuenta y el proyecto por los que se filtra la lista. */
  account: string;
  project: string;
  onSubmit: (req: ChatListReq) => void;
  onClose: () => void;
}

function Outcome({ move, stay }: { move: LocalChat[]; stay: number }) {
  if (move.length === 0) return <Callout>No hay ninguna que limpiar con estas condiciones.</Callout>;
  return (
    <Callout tone="warn" title={`${conversationsText(move.length)} a la papelera (${totalSize(move)})`}>
      <p>Se pueden restaurar durante 30 días. Antes verás la lista y lo confirmas.</p>
      {stay > 0 && <p>{stay} más {plural(stay, "se queda: está abierta, traspasada o su herramienta no deja borrarla", "se quedan: están abiertas, traspasadas o su herramienta no deja borrarlas")}.</p>}
    </Callout>
  );
}

/** «Limpiar las que no uso»: desde cuándo y de dónde, con cuántas son antes de seguir. */
export function PruneDialog({ chats, account, project, onSubmit, onClose }: Props) {
  const tools = useTools().data;
  const accounts = useAllAccounts().data;
  const [days, setDays] = useState("90");
  const [from, setFrom] = useState(account);
  const [folder, setFolder] = useState(project);
  const found = chats.filter((c) => matches(c, { ...NO_FILTER, account: from, project: folder, days: Number(days) }));
  const move = found.filter(canTrash);
  const submit = () => {
    const [tool = "", name = ""] = from.split("/");
    onSubmit({ ...ALL_CHATS, tool, account: name, project: folder, olderThanDays: Number(days) });
  };
  return (
    <Dialog open>
      <DialogContent title="Limpiar las que no uso" description="Van a la papelera de copysse. Lo que tengas en tu servidor y la memoria de los proyectos no se tocan." onEscape={onClose}>
        <SelectField label="Sin usar desde hace más de" value={days} onChange={setDays} options={DAYS} />
        <div className="grid gap-3 sm:grid-cols-2">
          <SelectField label="De la cuenta" value={from || ALL} onChange={(v) => setFrom(v === ALL ? "" : v)} options={[{ value: ALL, label: "Todas" }, ...accountOptions(chats, tools, accounts)]} />
          <SelectField label="Del proyecto" value={folder || ALL} onChange={(v) => setFolder(v === ALL ? "" : v)} options={[{ value: ALL, label: "Todos" }, ...projectOptions(chats)]} />
        </div>
        <div aria-live="polite"><Outcome move={move} stay={found.length - move.length} /></div>
        <DialogFooter>
          <Button onClick={onClose} data-autofocus>Cancelar</Button>
          <Button variant="primary" disabled={move.length === 0} onClick={submit}>{move.length > 0 ? `Limpiar ${move.length}…` : "Limpiar…"}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
