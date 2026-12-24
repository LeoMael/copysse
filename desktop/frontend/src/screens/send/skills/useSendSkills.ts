import { useState } from "react";
import type { ExtInventory, ExtItem } from "../../../bridge/extTypes";
import { bySource, extId, isFileKind, matchesExt, NO_FILTER, sortExts, whyNotCopyable, type ExtSource } from "../../../components/ext/extView";
import { passphraseProblem } from "../../../components/flow/passphrase";
import { usePassphrasePair, type PassphraseInput } from "../../../components/flow/usePassphrasePair";
import { useExtExportPath, useExtList } from "../../../hooks/extQueries";
import { useOperation, type Operation } from "../../../hooks/useOperation";
import type { Query } from "../../../hooks/useQuery";
import { destMissing, type Destination } from "../../../lib/destinations";
import { countText, formatSize } from "../../../lib/format";
import type { StartOp } from "../sendPart";
import type { SendFlowProps } from "../types";
import { LOOSE_REQ, useLoose, type LooseState } from "../useLoose";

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
  /** Dónde va en el servidor (undefined: a un archivo, o aún no se sabe) y, si va suelto, cómo. */
  place: Destination | undefined;
  loose: LooseState;
  out: string;
  summary: string | null;
  missing: string;
  /** Lee los secretos de sus campos; null si falta algo. */
  start: () => StartOp | null;
  op: Operation;
}

function whyNotHere(x: ExtItem, via: SendFlowProps["via"]): string {
  return whyNotCopyable(x) || (via === "server" && !isFileKind(x.kind) ? "no va al servidor: llévala en un archivo" : "");
}

/** Lo elegido y lo que se puede elegir de la cuenta de origen. */
function usePick({ via, tool, account, exts }: SendFlowProps, query: string) {
  const list = useExtList();
  const [ids, setIds] = useState<string[]>(exts ?? []);
  const [picked, setSource] = useState<string | null>(null);
  const items = list.data?.items ?? [];
  const ok = sortExts(items.filter((x) => !whyNotHere(x, via)));
  const sources = bySource(ok);
  const marked = ok.filter((x) => ids.includes(extId(x)));
  const first = marked[0] && `${marked[0].tool}/${marked[0].account}`;
  // La elegida aquí; si no, la cuenta con la que se llegó y, sin ella, la de lo marcado (o la primera).
  const find = (key: string | null | undefined) => sources.find((s) => s.key === key);
  const source = find(picked) ?? find(tool && `${tool}/${account ?? ""}`) ?? find(first) ?? sources.find((s) => s.tool === tool) ?? sources[0];
  const chosen = source?.items.filter((x) => ids.includes(extId(x))) ?? [];
  const others = marked.filter((x) => !chosen.includes(x));
  const rejected = items.filter((x) => exts?.includes(extId(x))).map((x) => ({ name: x.name, why: whyNotHere(x, via) })).filter((r) => r.why);
  const visible = source?.items.filter((x) => matchesExt(x, { ...NO_FILTER, query })) ?? [];
  return { list, ids, setIds, sources, source, setSource, visible, chosen, others, rejected };
}

/** Subirlas al workspace elegido o sueltas; null si falta la frase. */
function pushSkills({ kind, server, space }: Destination, loose: LooseState, refs: ExtItem[], replace: boolean, withSecrets: boolean): StartOp | null {
  if (kind !== "loose") return (b) => b.StartExtPush({ server, space, refs, fav: false, fromTool: "", fromAccount: "", replace, withSecrets });
  const taken = loose.take(refs.length);
  return taken && ((b) => b.StartLoosePush({ ...LOOSE_REQ, server, kind: "skill", tool: refs[0]!.tool, account: refs[0]!.account, refs, withSecrets, ...taken.how }, taken.secret));
}

/** Estado de Llevar → Skills. Cada operación es de una sola cuenta: lo marcado de las demás se conserva. */
export function useSendSkills(props: SendFlowProps): SendSkillsState {
  const { via, dest } = props;
  const [form, setForm] = useState<SkillsForm>({ query: "", replace: false, withSecrets: false, out: null });
  const pick = usePick(props, form.query);
  const pass = usePassphrasePair();
  const loose = useLoose();
  const op = useOperation();
  const { chosen, source } = pick;
  const file = via === "file";
  const proposed = useExtExportPath(source?.tool ?? "", file);
  const out = file ? form.out ?? proposed.data ?? "" : "";
  const place = file ? undefined : dest.current;
  const single = place?.kind === "loose";
  const missing = chosen.length === 0 ? "Marca al menos una skill." : file
    ? (!out ? "Elige dónde se guarda." : form.withSecrets ? passphraseProblem(pass.pass) : "")
    : destMissing(place) || (single ? loose.missing : "");
  const start = (): StartOp | null => {
    if (chosen.length === 0) return null;
    const { withSecrets, replace } = form;
    if (!file) return place && !destMissing(place) ? pushSkills(place, loose, chosen, replace, withSecrets) : null;
    const secret = withSecrets ? pass.take() : "";
    if (!out || secret === null) return null;
    return (b) => b.StartExtExport({ refs: chosen, withSecrets, out }, secret);
  };
  const summary = chosen.length > 0 ? `${countText(chosen.length, "skill", "skills")} · ${formatSize(chosen.reduce((n, x) => n + x.size, 0))}` : null;
  return { ...pick, form, patch: (p) => setForm((f) => ({ ...f, ...p })), pass, place, loose, op, out, missing, start, summary };
}
