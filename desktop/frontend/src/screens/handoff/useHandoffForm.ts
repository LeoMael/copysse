import { useState } from "react";
import type { HandoffPlan } from "../../bridge/handoffTypes";
import type { Server } from "../../bridge/serverTypes";
import type { Session } from "../../bridge/types";
import { useHandoffPlan } from "../../hooks/handoffQueries";
import { useSessions } from "../../hooks/queries";
import { lastUsedServer, personalServers, useServers } from "../../hooks/serverQueries";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { useDebounced } from "../../hooks/useDebounced";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import { chatsIn, EMPTY_HANDOFF, pickChat, recentProjects, requestOf, type HandoffForm, type RecentProject } from "./handoffFields";

export interface HandoffState {
  form: HandoffForm;
  patch: (p: Partial<HandoffForm>) => void;
  /** La carpeta del proyecto (la elegida o la de la conversación más reciente). */
  project: string;
  projects: RecentProject[];
  sessions: Query<unknown>;
  /** Las conversaciones del proyecto y la elegida. */
  chats: Session[];
  chat: Session | undefined;
  servers: Server[] | undefined;
  server: string;
  plan: Query<HandoffPlan>;
  /** El proyecto es un repositorio git (según la última revisión con la foto por defecto). */
  git: boolean | undefined;
  /** Pasar el trabajo y, aparte, los arreglos de la comprobación (subir copysse, permisos). */
  op: Operation;
  fix: Operation;
  onFix: (fixId: string) => void;
  submit: () => void;
}

/** Todo el estado de «Pasar el trabajo al servidor» (con `initialChat`, empieza en ella y en su proyecto). Cambiar de cuenta vuelve a empezar por el proyecto. */
export function useHandoffForm(choice: AccountChoice, initialChat = ""): HandoffState {
  const tool = choice.tool?.id ?? "";
  const { account } = choice;
  const [form, setForm] = useState<HandoffForm>({ ...EMPTY_HANDOFF, chat: initialChat });
  const patch = (p: Partial<HandoffForm>) => setForm((f) => ({ ...f, ...p }));
  const sessions = useSessions(tool, account);
  const all = sessions.data?.items ?? [];
  const projects = recentProjects(all);
  const project = form.project || all.find((c) => c.id === initialChat)?.cwd || projects[0]?.dir || "";
  const chats = chatsIn(all, project);
  const chat = pickChat(chats, form.chat);
  const servers = personalServers(useServers().data);
  const server = form.server || lastUsedServer(servers)?.name || "";
  const remote = useDebounced(form.remoteAccount, 400);
  const ready = project && chat && server && tool;
  const [git, setGit] = useState<{ project: string; git: boolean } | null>(null);
  const isGit = git?.project === project ? git.git : undefined;
  // La historia solo viaja con la foto git (la elegida o, sin elegir, la de un repositorio).
  const request = () => requestOf({ ...form, project }, tool, account, server, chat!.id, remote, form.snapshot ? form.snapshot === "git" : isGit !== false);
  const plan = useHandoffPlan(ready ? request() : null);
  const known = plan.data?.ready && !form.snapshot ? plan.data.snapshot === "git" : undefined;
  if (known !== undefined && (git?.project !== project || git.git !== known)) setGit({ project, git: known });
  const op = useOperation();
  const fix = useOperation();
  const onFix = (fixId: string) => void fix.run((b) => (fixId === "install-copysse" ? b.StartInstallCopysse(server) : b.StartServerCheck(server)));
  const submit = () => {
    if (!ready || !plan.data?.ready) return;
    void op.run((b) => b.StartHandoff(request()));
  };
  return { form, patch, project, projects, sessions, chats, chat, servers, server, plan, git: isGit,
    op, fix, onFix, submit };
}
