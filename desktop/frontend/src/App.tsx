import { useEffect, useRef, useState } from "react";
import { useBridge } from "./bridge/context";
import { Sidebar } from "./components/shell/Sidebar";
import { TopBar } from "./components/shell/TopBar";
import { AccountsScreen } from "./screens/accounts/AccountsScreen";
import { DoctorScreen } from "./screens/doctor/DoctorScreen";
import { HomeScreen } from "./screens/home/HomeScreen";
import { ImportFileScreen } from "./screens/importFile/ImportFileScreen";
import { ReceiveAccountScreen } from "./screens/receiveAccount/ReceiveAccountScreen";
import { ReceiveChatsScreen } from "./screens/receiveChats/ReceiveChatsScreen";
import { SendAccountScreen } from "./screens/sendAccount/SendAccountScreen";
import { SendChatsScreen } from "./screens/sendChats/SendChatsScreen";
import { SetupScreen } from "./screens/setup/SetupScreen";
import { HubChatsScreen } from "./screens/hubChats/HubChatsScreen";
import { ServerContentScreen } from "./screens/serverContent/ServerContentScreen";
import { ServerScreen } from "./screens/server/ServerScreen";
import { TeamScreen } from "./screens/team/TeamScreen";
import { HandoffScreen } from "./screens/handoff/HandoffScreen";
import type { NavTarget, WizardProps } from "./screens/types";

function Screen({ nav, props }: { nav: NavTarget; props: WizardProps }) {
  switch (nav.screen) {
    case "home": return <HomeScreen {...props} />;
    case "importFile": return <ImportFileScreen {...props} />;
    case "sendAccount": return <SendAccountScreen {...props} />;
    case "receiveAccount": return <ReceiveAccountScreen {...props} />;
    case "sendChats": return <SendChatsScreen {...props} />;
    case "receiveChats": return <ReceiveChatsScreen {...props} />;
    case "accounts": return <AccountsScreen {...props} />;
    case "doctor": return <DoctorScreen {...props} />;
    case "setup": return <SetupScreen {...props} />;
    case "server": return <ServerScreen {...props} />;
    case "serverContent": return <ServerContentScreen {...props} />;
    case "hubChats": return <HubChatsScreen {...props} />;
    case "team": return <TeamScreen {...props} />;
    case "handoff": return <HandoffScreen {...props} />;
  }
}

/** La primera vez en este equipo se abre "Preparar este equipo" (si el usuario aún no se ha movido). */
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
  const go = (screen: NavTarget["screen"]) => onNavigate({ screen });
  useFirstRun(() => setNav((cur) => (cur.n === 0 ? { to: { screen: "setup" }, n: 1 } : cur)));
  const props: WizardProps = { tool: nav.to.tool, account: nav.to.account, path: nav.to.path, via: nav.to.via, team: nav.to.team,
    handoff: nav.to.handoff, onNavigate };

  return (
    <div className="flex h-full overflow-hidden bg-background">
      <Sidebar current={nav.to.screen} onGo={go} />
      <div className="flex min-w-0 flex-1 flex-col">
        <TopBar screen={nav.to.screen} onGo={go} />
        <main className="min-h-0 flex-1 overflow-y-auto [scrollbar-gutter:stable]">
          <Screen key={nav.n} nav={nav.to} props={props} />
        </main>
      </div>
    </div>
  );
}
