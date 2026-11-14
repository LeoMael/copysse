import { useState } from "react";
import { Sidebar } from "./components/Sidebar";
import { AccountsScreen } from "./screens/accounts/AccountsScreen";
import { DoctorScreen } from "./screens/doctor/DoctorScreen";
import { HomeScreen } from "./screens/home/HomeScreen";
import { ImportFileScreen } from "./screens/importFile/ImportFileScreen";
import { ReceiveAccountWizard } from "./screens/receiveAccount/ReceiveAccountWizard";
import { ReceiveChatsWizard } from "./screens/receiveChats/ReceiveChatsWizard";
import { SendAccountWizard } from "./screens/sendAccount/SendAccountWizard";
import { SendChatsWizard } from "./screens/sendChats/SendChatsWizard";
import type { NavTarget, WizardProps } from "./screens/types";

function Screen({ nav, tool, setTool, onNavigate }: { nav: NavTarget; tool: string; setTool: (t: string) => void; onNavigate: WizardProps["onNavigate"] }) {
  const props: WizardProps = { tool: nav.tool ?? tool, account: nav.account, path: nav.path, onNavigate };
  switch (nav.screen) {
    case "home": return <HomeScreen tool={tool} onTool={setTool} onNavigate={onNavigate} />;
    case "importFile": return <ImportFileScreen {...props} />;
    case "sendAccount": return <SendAccountWizard {...props} />;
    case "receiveAccount": return <ReceiveAccountWizard {...props} />;
    case "sendChats": return <SendChatsWizard {...props} />;
    case "receiveChats": return <ReceiveChatsWizard {...props} />;
    case "accounts": return <AccountsScreen {...props} />;
    case "doctor": return <DoctorScreen />;
  }
}

export function App() {
  const [nav, setNav] = useState<{ to: NavTarget; n: number }>({ to: { screen: "home" }, n: 0 });
  // Herramienta elegida en Inicio ("" = la primera disponible, Claude Code en la práctica).
  const [tool, setTool] = useState("");
  const onNavigate = (to: NavTarget) => setNav((cur) => ({ to, n: cur.n + 1 }));

  return (
    <div className="app">
      <Sidebar current={nav.to.screen} onGo={(screen) => onNavigate({ screen })} />
      <main className="main">
        <Screen key={nav.n} nav={nav.to} tool={tool} setTool={setTool} onNavigate={onNavigate} />
      </main>
    </div>
  );
}
