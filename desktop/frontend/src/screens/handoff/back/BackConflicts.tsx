import { TriangleAlert } from "lucide-react";
import { useEffect, useRef } from "react";
import type { HandoffReturn } from "../../../bridge/handoffTypes";
import type { Line } from "../../../bridge/types";
import { Callout } from "../../../components/Callout";
import { CommandBox } from "../../../components/CommandBox";
import { CopyButton } from "../../../components/CopyButton";
import { NextSteps } from "../../../components/flow/NextSteps";
import { LineList } from "../../../components/LineList";
import { Button } from "../../../components/ui/button";
import { Disclosure } from "../../../components/ui/collapsible";
import { countText } from "../../../lib/format";
import type { Navigate } from "../../types";
import { chatText } from "./BackDone";
import { BackNotes, reviewCommand, serverText } from "./BackNotes";

/** Cómo seguir, según la foto: con git las marcas van dentro del archivo; con el árbol entero, al lado. */
function steps(back: HandoffReturn) {
  const fix = back.snapshot === "rsync"
    ? <>Abre cada archivo y su versión del servidor, <strong>&lt;archivo&gt;.servidor</strong>; junta en el tuyo lo que quieras quedarte y borra el .servidor.</>
    : <>Abre cada archivo y busca las marcas <strong>&lt;&lt;&lt;&lt;&lt;&lt;&lt;</strong>, <strong>=======</strong> y <strong>&gt;&gt;&gt;&gt;&gt;&gt;&gt;</strong>: arriba está lo tuyo, abajo lo del servidor. Deja lo que quieras y borra las marcas.</>;
  const cmd = reviewCommand(back);
  const review = cmd ? <>Cuando no quede ninguna marca, revisa todo con <strong>{cmd}</strong> (enseña también los archivos nuevos) y haz commit.</>
    : <>Cuando no quede ninguna marca, revisa todo en tu editor y haz commit.</>;
  return [fix, review, chatText(back), serverText(back)];
}

/**
 * Traído con conflictos (en la CLI, el código 4): qué pasó en palabras simples, qué archivos tienen marcas, dónde está
 * lo que había aquí y lo del servidor, y cómo seguir. Nada se perdió.
 */
export function BackConflicts({ back, result, onNavigate }: { back: HandoffReturn; result: Line[]; onNavigate: Navigate }) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);
  const n = back.conflicts.length;
  return (
    <section aria-label="Traído con conflictos" className="flex flex-col gap-5 rounded-xl border border-warning/30 bg-surface px-6 py-5 shadow-sm">
      <div className="flex items-start gap-4">
        <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-warning-soft text-warning-foreground"><TriangleAlert className="size-5" aria-hidden="true" /></span>
        <div className="flex flex-col gap-0.5">
          <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold leading-7 outline-none">El trabajo ya está aquí, con {countText(n, "archivo", "archivos")} que revisar</h2>
          <p className="text-[0.8125rem] text-muted-foreground">
            Mientras el agente trabajaba en {back.server}, tú también cambiaste {n === 1 ? "ese archivo" : "esos archivos"} aquí. copysse no elige por
            ti: {back.snapshot === "rsync" ? "deja tu versión y, al lado, la del servidor" : "deja los dos cambios en el archivo, con marcas"}. Lo demás
            ({countText(back.applied, "archivo", "archivos")}) ya está aquí, sin commit.
          </p>
        </div>
      </div>
      <Callout tone="warn" title={`${n === 1 ? "Archivo" : "Archivos"} con conflicto, en ${back.root}`}>
        <ul className="flex flex-col gap-1">{back.conflicts.map((c) => <li key={c}><code className="text-[0.78125rem]">{c}</code></li>)}</ul>
        <div><CopyButton text={back.root} label="Copiar la carpeta del proyecto" /></div>
      </Callout>
      <BackNotes back={back} />
      <NextSteps title="Cómo seguir" steps={steps(back)} />
      <Disclosure label="Nada se ha perdido: dónde está cada versión">
        <div className="flex flex-col gap-2 text-[0.8125rem]">
          {back.backup && <><p>Lo que tenías aquí justo antes de volver:</p><CommandBox command={back.backup} label="Respaldo de antes de volver" /></>}
          {back.branch && <><p>La historia del servidor, con los commits del agente, en la rama:</p><CommandBox command={back.branch} label="Rama con lo del servidor" /></>}
          {result.length > 0 && <LineList lines={result} />}
        </div>
      </Disclosure>
      <div className="flex flex-wrap gap-2 border-t border-border pt-4">
        <Button variant="primary" onClick={() => onNavigate({ screen: "home" })}>Volver al inicio</Button>
      </div>
    </section>
  );
}
