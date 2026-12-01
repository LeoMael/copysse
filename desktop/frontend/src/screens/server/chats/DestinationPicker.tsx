import { User, UsersRound } from "lucide-react";
import { Segment, Segmented } from "../../../components/ui/segmented";
import type { Destinations } from "./useDestinations";

/** «Dónde: Mi espacio · Grupo acme». Solo si hay dónde elegir. */
export function DestinationPicker({ dest }: { dest: Destinations }) {
  if (dest.list.length < 2 || !dest.current) return null;
  return (
    <div className="flex flex-col gap-1.5">
      <p className="text-[0.8125rem] font-medium leading-5" aria-hidden="true">Dónde</p>
      <Segmented label="Dónde">
        {dest.list.map((d) => (
          <Segment key={d.key} active={d.key === dest.current?.key} onClick={() => dest.set(d.key)}>
            {d.team ? <UsersRound aria-hidden="true" /> : <User aria-hidden="true" />} {d.label}
          </Segment>
        ))}
      </Segmented>
    </div>
  );
}
