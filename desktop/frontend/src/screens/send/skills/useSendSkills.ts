import { useState } from "react";
import type { ExtInventory, ExtItem } from "../../../bridge/extTypes";
import { bySource, clashing, extId, isFileKind, matchesExt, NO_FILTER, sortExts, whyNotCopyable, type ExtSource } from "../../../components/ext/extView";
import { passphraseProblem } from "../../../components/flow/passphrase";
import { usePassphrasePair, type PassphraseInput } from "../../../components/flow/usePassphrasePair";
import { useExtExportPath, useExtList } from "../../../hooks/extQueries";
import { useAllAccounts } from "../../../hooks/queries";
import { useOperation, type Operation } from "../../../hooks/useOperation";
import type { Query } from "../../../hooks/useQuery";
import { countText, formatSize } from "../../../lib/format";
import type { StartOp } from "../sendPart";
import type { SendFlowProps } from "../types";

export interface SkillsForm {
  query: string;
  replace: boolean;
  withSecrets: boolean;
  /** null = la ruta propuesta. */
  out: string | null;
}

export interface SendSkillsState {
  list: Query<ExtInventory>;
  form: SkillsForm;
  patch: (p: Partial<SkillsForm>) => void;
  /** De dónde se puede llevar algo, y de dónde se lleva ahora. */
  sources: ExtSource[];
  source: ExtSource | undefined;
  setSource: (key: string) => void;
  visible: ExtItem[];
  chosen: ExtItem[];
  /** Las marcadas de otras cuentas: van aparte. */
  others: ExtItem[];
  /** Las que llegaron marcadas y no pueden ir a ese destino, con el motivo. */
  rejected: { name: string; why: string }[];
  ids: string[];
  setIds: (ids: string[]) => void;
  pass: PassphraseInput;
  out: string;
  summary: string | null;
  missing: string;
  /** Lee los secretos de sus campos; null si falta algo. */
  start: () => StartOp | null;
  op: Operation;
}

function whyNotHere(x: ExtItem, clashes: Set<string>, via: SendFlowProps["via"]): string {
  return whyNotCopyable(x, clashes) || (via === "server" && !isFileKind(x.kind) ? "no va al servidor: llévala en un archivo" : "");
}

/** Lo elegido y lo que se puede elegir de la cuenta de origen. */
function usePick({ via, tool, account, exts }: SendFlowProps, query: string) {
  const list = useExtList();
  const accounts = useAllAccounts().data ?? [];
  const [ids, setIds] = useState<string[]>(exts ?? []);
  const [picked, setSource] = useState<string | null>(null);
  const items = list.data?.items ?? [];
  const clashes = clashing(items, accounts);
  const ok = sortExts(items.filter((x) => !whyNotHere(x, clashes, via)));
  const sources = bySource(ok);
  const marked = ok.filter((x) => ids.includes(extId(x)));
  const first = marked[0] && `${marked[0].tool}/${marked[0].account}`;
  // La elegida aquí; si no, la cuenta con la que se llegó y, sin ella, la de lo marcado (o la primera).
  const find = (key: string | null | undefined) => sources.find((s) => s.key === key);
  const source = find(picked) ?? find(tool && `${tool}/${account ?? ""}`) ?? find(first) ?? sources.find((s) => s.tool === tool) ?? sources[0];
  const chosen = source?.items.filter((x) => ids.includes(extId(x))) ?? [];
  const others = marked.filter((x) => !chosen.includes(x));
  const rejected = items.filter((x) => exts?.includes(extId(x))).map((x) => ({ name: x.name, why: whyNotHere(x, clashes, via) })).filter((r) => r.why);
  const visible = source?.items.filter((x) => matchesExt(x, { ...NO_FILTER, query })) ?? [];
  return { list, ids, setIds, sources, source, setSource, visible, chosen, others, rejected };
}

/** Estado de Llevar → Skills. Cada operación es de una sola cuenta: lo marcado de las demás se conserva. */
export function useSendSkills(props: SendFlowProps): SendSkillsState {
  const { via, server } = props;
  const [form, setForm] = useState<SkillsForm>({ query: "", replace: false, withSecrets: false, out: null });
  const pick = usePick(props, form.query);
  const pass = usePassphrasePair();
  const op = useOperation();
  const { chosen, source } = pick;
  const file = via === "file";
  const proposed = useExtExportPath(source?.tool ?? "", file);
  const out = file ? form.out ?? proposed.data ?? "" : "";
  const phrase = file && form.withSecrets ? passphraseProblem(pass.pass) : "";
  const missing = chosen.length === 0 ? "Marca al menos una skill." : file && !out ? "Elige dónde se guarda." : phrase;
  const start = (): StartOp | null => {
    if (chosen.length === 0) return null;
    const { withSecrets, replace } = form;
    if (!file) return (b) => b.StartExtPush({ server: server?.name ?? "", refs: chosen, fav: false, fromTool: "", fromAccount: "", replace, withSecrets });
    const secret = withSecrets ? pass.take() : "";
    if (!out || secret === null) return null;
    return (b) => b.StartExtExport({ refs: chosen, withSecrets, out }, secret);
  };
  const summary = chosen.length > 0 ? `${countText(chosen.length, "skill", "skills")} · ${formatSize(chosen.reduce((n, x) => n + x.size, 0))}` : null;
  return { ...pick, form, patch: (p) => setForm((f) => ({ ...f, ...p })), pass, op, out, missing, start, summary };
}
