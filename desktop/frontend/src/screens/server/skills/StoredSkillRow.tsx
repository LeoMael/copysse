import { ArrowDownToLine, Eye, Trash2 } from "lucide-react";
import type { RemoteExt } from "../../../bridge/extTypes";
import { FavoriteButton } from "../../../components/ext/FavoriteButton";
import { RemoteExtInfo } from "../../../components/ext/RemoteExtInfo";
import { Button } from "../../../components/ui/button";

interface Props {
  ext: RemoteExt;
  busy: boolean;
  onView: () => void;
  onPull: () => void;
  onRemove: () => void;
}

/** Una skill guardada en el servidor, con su estado y sus acciones (borrar es solo del servidor). */
export function StoredSkillRow({ ext, busy, onView, onPull, onRemove }: Props) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <FavoriteButton ext={ext} />
      <RemoteExtInfo ext={ext} />
      <span className="ml-auto flex flex-wrap justify-end gap-1.5">
        <Button size="sm" onClick={onView} aria-label={`Ver «${ext.name}»`}><Eye aria-hidden="true" /> Ver</Button>
        <Button size="sm" disabled={busy} onClick={onPull} aria-label={`Bajar «${ext.name}»`}><ArrowDownToLine aria-hidden="true" /> Bajar a…</Button>
        <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy} onClick={onRemove}
          title="Borrar del servidor" aria-label={`Borrar del servidor «${ext.name}»`}><Trash2 aria-hidden="true" /> <span className="@max-[60rem]/list:sr-only">Borrar del servidor…</span></Button>
      </span>
    </li>
  );
}
