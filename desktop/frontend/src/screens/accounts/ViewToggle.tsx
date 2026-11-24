import { LayoutGrid, List } from "lucide-react";
import { Segment, Segmented } from "../../components/ui/segmented";

export type AccountsView = "list" | "cards";

export const ACCOUNTS_VIEWS: readonly AccountsView[] = ["list", "cards"];

/** «Lista / Tarjetas»: cómo se ven las cuentas. La información y las acciones son las mismas. */
export function ViewToggle({ view, onView }: { view: AccountsView; onView: (v: AccountsView) => void }) {
  return (
    <Segmented label="Vista">
      <Segment active={view === "list"} onClick={() => onView("list")}><List aria-hidden="true" />Lista</Segment>
      <Segment active={view === "cards"} onClick={() => onView("cards")}><LayoutGrid aria-hidden="true" />Tarjetas</Segment>
    </Segmented>
  );
}
