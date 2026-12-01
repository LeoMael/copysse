import type { ScreenId } from "../../screens/types";
import { HealthButton } from "./HealthButton";
import { NAV_ITEMS } from "./nav";

interface Props {
  screen: ScreenId;
  onGo: (screen: ScreenId) => void;
}

/** Barra superior: dónde estás y, a la derecha, cómo está el equipo (lleva a Este equipo). */
export function TopBar({ screen, onGo }: Props) {
  const item = NAV_ITEMS.find((n) => n.id === screen);
  const Icon = item?.icon;
  return (
    <header className="flex h-13 shrink-0 items-center justify-between gap-4 border-b border-border bg-surface/80 px-(--gutter) backdrop-blur" aria-label="Barra superior">
      <p className="flex items-center gap-2 text-[0.8125rem] font-medium text-muted-foreground">
        {Icon && <Icon className="size-4" aria-hidden="true" />}
        {item?.label}
      </p>
      <HealthButton onGo={() => onGo("device")} />
    </header>
  );
}
