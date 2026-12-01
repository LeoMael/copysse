import type { ChatRemoveInfo } from "../../bridge/contentTypes";
import { formatSize, sessionTitle } from "../../lib/format";
import { Callout } from "../Callout";

function Titles({ titles }: { titles: string[] }) {
  return <ul className="flex flex-col gap-0.5 pl-4">{titles.map((t, i) => <li key={i} className="list-disc font-medium">«{sessionTitle(t)}»</li>)}</ul>;
}

/**
 * Borrar conversaciones del servidor (server_chat_rm): lo que se libera, que lo de este equipo no se toca y, en rojo, de
 * cuáles podría no quedar ninguna copia.
 */
export function RemoveDetails({ info }: { info: ChatRemoveInfo }) {
  const { onlyCopy, newer } = info;
  return (
    <div role="group" aria-label="Qué se borra" className="flex flex-col gap-3 text-[0.8125rem]">
      {onlyCopy.length > 0 && (
        <Callout tone="danger" role="alert" title={onlyCopy.length === 1 ? "Puede ser la única copia" : "Pueden ser las únicas copias"}>
          <Titles titles={onlyCopy} />
          <p>
            {onlyCopy.length === 1 ? "No está en este equipo" : "No están en este equipo"}:
            si ningún otro equipo la bajó, se pierde para siempre. Si la quieres, responde «No» y tráela antes.
          </p>
        </Callout>
      )}
      {newer.length > 0 && (
        <Callout tone="warn" title="En el servidor hay partes que no están aquí">
          <Titles titles={newer} />
          <p>Se pierden al borrarla. Si las quieres, responde «No» y tráela antes.</p>
        </Callout>
      )}
      <p>
        La copia de este equipo, si la hay, <strong className="font-semibold">no se toca</strong>: solo se borra del servidor
        (se liberan {formatSize(info.freed)}).
      </p>
    </div>
  );
}
