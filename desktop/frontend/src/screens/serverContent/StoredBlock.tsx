import type { StoredChat, StoredChatRef, StoredSpace } from "../../bridge/contentTypes";
import type { Navigate } from "../types";
import { Block } from "./Block";
import { StoredSpaceSection } from "./StoredSpaceSection";

export interface StoredActions {
  /** Hay una operación en marcha: nada más se puede empezar. */
  busy: boolean;
  onPull: (space: StoredSpace, chat: StoredChat) => void;
  onRemove: (space: StoredSpace, chat: StoredChat) => void;
  onVersions: (ref: StoredChatRef) => void;
  onNavigate: Navigate;
}

/** «Guardado allí»: lo que de verdad está en el servidor, por espacio (el tuyo y cada grupo). El que no se lee lo dice. */
export function StoredBlock({ spaces, ...actions }: { spaces: StoredSpace[] } & StoredActions) {
  return (
    <Block title="Guardado allí" description="Solo lo que de verdad está en el servidor. Lo que falta por subir está en «Conversaciones en tu servidor» → «Solo aquí».">
      <div className="flex flex-col gap-6">
        {spaces.map((s) => <StoredSpaceSection key={`${s.server}/${s.team}`} space={s} {...actions} />)}
      </div>
    </Block>
  );
}
