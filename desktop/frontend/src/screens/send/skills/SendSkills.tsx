import { ArrowUpFromLine, FileArchive } from "lucide-react";
import { useState } from "react";
import { CopyExts } from "../../../components/ext/CopyExts";
import { extId } from "../../../components/ext/extView";
import { usePlaces } from "../../../components/ext/usePlaces";
import { useDone } from "../../../components/flow/useDone";
import { WizardAside } from "../../../components/flow/WizardAside";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import { destMissing, destText } from "../../../lib/destinations";
import { countText } from "../../../lib/format";
import { LooseSection } from "../LooseSection";
import { useSendPart } from "../sendPart";
import type { SendFlowProps } from "../types";
import { PickSkills } from "./PickSkills";
import { FILE_NEXT, SendSkillsDone, SERVER_NEXT } from "./SendSkillsDone";
import { SkillsOptions } from "./SkillsOptions";
import { useSendSkills, type SendSkillsState } from "./useSendSkills";

/** Sola (sin más cosas marcadas): su botón, su panel lateral y su diálogo. */
function Alone({ s, server }: { s: SendSkillsState; server?: string }) {
  const { place } = usePlaces();
  const n = s.chosen.length;
  const run = () => { const start = s.start(); if (start) void s.op.run(start); };
  const what = countText(n, "skill", "skills");
  return (
    <>
      <ActionBar hint={s.missing || `${s.summary}. Antes lo confirmas.`}>
        <Button variant="primary" disabled={n === 0 || (server ? destMissing(s.place) !== "" : !s.out) || s.op.state.phase !== "idle"} onClick={run}>
          {server ? <ArrowUpFromLine aria-hidden="true" /> : <FileArchive aria-hidden="true" />}
          {server ? `Subir ${n > 0 ? what : "skills"} a ${server}` : `Crear archivo${n > 0 ? ` con ${what}` : ""}`}
        </Button>
      </ActionBar>
      <WizardAside nextTitle="En el otro equipo" next={server ? SERVER_NEXT : FILE_NEXT} items={[
        { label: "De", value: s.source ? place(s.source) : null },
        { label: "Skills", value: s.summary },
        { label: "A dónde", value: s.place ? destText(s.place) : server ?? "Un archivo" },
      ]} />
      <OpDialog title="Llevar skills" op={s.op} inlineDone />
    </>
  );
}

/** Llevar → Skills: cuáles (de una cuenta cada vez) y, según el destino, el archivo o qué se sube. Los secretos, apagados. */
export function SendSkills(props: SendFlowProps) {
  const { via, onDone, onNavigate } = props;
  const s = useSendSkills(props);
  const [copying, setCopying] = useState(false);
  const file = via === "file";
  const server = file ? undefined : props.server?.name;
  const loose = s.place?.kind === "loose";
  const { grouped, from } = useSendPart("skills", { summary: s.summary, missing: s.missing, steps: loose ? 3 : 2, out: s.out, start: s.start });
  const done = !grouped && s.op.state.phase === "done";
  useDone(done, onDone);
  if (done) {
    const more = () => {
      const next = s.others[0]!;
      const sent = s.chosen.map(extId);
      s.setIds(s.ids.filter((id) => !sent.includes(id)));
      s.setSource(`${next.tool}/${next.account}`);
      s.patch({ out: null, query: "" });
      s.op.reset();
    };
    return <SendSkillsDone s={s} server={server} onMore={more} onHome={() => onNavigate({ screen: "home" })} onSee={() => onNavigate({ screen: "server", tab: loose ? "spaces" : "skills", ...(s.place?.space ? { space: s.place.space } : {}) })} />;
  }
  return (
    <>
      <PickSkills n={from} s={s} onCopy={grouped ? undefined : () => setCopying(true)} />
      <SkillsOptions n={from + 1} s={s} file={file} />
      {s.place?.kind === "loose" && <LooseSection n={from + 2} s={s.loose} count={s.chosen.length} server={s.place.server} />}
      {!grouped && <Alone s={s} server={server} />}
      {copying && <CopyExts items={s.chosen} onClose={() => setCopying(false)} />}
    </>
  );
}
