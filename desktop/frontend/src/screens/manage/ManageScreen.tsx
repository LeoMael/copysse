import { MessagesSquare, Puzzle, Users } from "lucide-react";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Tabs, type TabItem } from "../../components/ui/tabs";
import { AccountsPanel } from "../accounts/AccountsPanel";
import type { ManageTab, ScreenProps } from "../types";
import { ManageChats } from "./chats/ManageChats";
import { ManageSkills } from "./skills/ManageSkills";

/** Gestión: las cuentas, las skills y las conversaciones de este equipo, cada una con sus acciones. Abre en Cuentas. */
export function ManageScreen(props: ScreenProps) {
  const items: TabItem<ManageTab>[] = [
    { id: "accounts", label: "Cuentas", icon: Users, content: <AccountsPanel {...props} /> },
    { id: "skills", label: "Skills", icon: Puzzle, content: <ManageSkills {...props} /> },
    { id: "chats", label: "Conversaciones", icon: MessagesSquare, content: <ManageChats {...props} /> },
  ];
  return (
    <Page size="full" fill>
      <PageHeader title="Gestión" description="Lo que hay en este equipo: verlo, continuarlo, enviarlo y borrarlo." />
      <Tabs label="Qué ver de este equipo" items={items} initial={props.tab} fill />
    </Page>
  );
}
