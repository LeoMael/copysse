import { useEffect, useRef, useState, type ReactNode } from "react";
import { useBridge } from "./bridge/context";
import { useFollowSystemTheme } from "./hooks/useAppearance";
import { Sidebar } from "./components/shell/Sidebar";
import { TopBar } from "./components/shell/TopBar";
import { DeviceScreen } from "./screens/device/DeviceScreen";
import { HomeScreen } from "./screens/home/HomeScreen";
import { ManageScreen } from "./screens/manage/ManageScreen";
import { ReceiveScreen } from "./screens/receive/ReceiveScreen";
import { SendScreen } from "./screens/send/SendScreen";
import { ServerScreen } from "./screens/server/ServerScreen";
import { SettingsScreen } from "./screens/settings/SettingsScreen";
import type { NavTarget, ScreenId, ScreenProps } from "./screens/types";

const SCREENS: Record<ScreenId, (props: ScreenProps) => ReactNode> = {
  home: HomeScreen, manage: ManageScreen, send: SendScreen, receive: ReceiveScreen, server: ServerScreen, device: DeviceScreen,
  settings: SettingsScreen,
};

/** La primera vez en este equipo se abre «Este equipo», para prepararlo (si el usuario aún no se ha movido). */
function useFirstRun(open: () => void) {
  const bridge = useBridge();
  const openRef = useRef(open);
  useEffect(() => { openRef.current = open; });
  useEffect(() => {
    let alive = true;
    bridge.FirstRun().then((first) => alive && first && openRef.current(), () => {});
    return () => { alive = false; };
  }, [bridge]);
}

export function App() {
  const [nav, setNav] = useState<{ to: NavTarget; n: number }>({ to: { screen: "home" }, n: 0 });
  const onNavigate = (to: NavTarget) => setNav((cur) => ({ to, n: cur.n + 1 }));
  const go = (screen: ScreenId) => onNavigate({ screen });
  useFirstRun(() => setNav((cur) => (cur.n === 0 ? { to: { screen: "device" }, n: 1 } : cur)));
  useFollowSystemTheme();
  const { screen, ...target } = nav.to;
  const Screen = SCREENS[screen];

  return (
    <div className="flex h-full overflow-hidden bg-background max-sm:flex-col-reverse">
      <Sidebar current={screen} onGo={go} />
      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <TopBar screen={screen} onGo={go} />
        {/* Cada pantalla (Page) se desplaza dentro y mide este hueco: @container main. */}
        <main className="min-h-0 min-w-0 flex-1 [container:main/size]">
          <Screen key={nav.n} {...target} onNavigate={onNavigate} />
        </main>
      </div>
    </div>
  );
}
