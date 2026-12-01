import type { HandoffReturn } from "../../../bridge/handoffTypes";
import { Callout } from "../../../components/Callout";
import { LineList } from "../../../components/LineList";

/**
 * Con git, la orden que enseña lo que escribió esta vuelta: git diff entre lo de aquí justo antes y lo escrito (también
 * los archivos nuevos); "" con el árbol entero.
 */
export function reviewCommand(back: HandoffReturn): string {
  if (back.snapshot !== "git" || !back.backup) return "";
  const before = back.backup.replace(/^refs\//, "");
  return back.written ? `git diff ${before} ${back.written.replace(/^refs\//, "")}` : `git diff ${before}`;
}

/** Cómo revisar lo traído: con git, comparándolo con lo que había aquí justo antes. */
export function reviewText(back: HandoffReturn): string {
  return reviewCommand(back)
    ? `Revisa los cambios en tu editor o con ${reviewCommand(back)}, y haz commit cuando te parezca bien.`
    : "Revisa los cambios en tu editor y haz commit cuando te parezca bien.";
}

/**
 * Dónde quedó lo que no se escribió: la rama de vuelta (git; lo que suele llevar secretos, solo en sensitiveRef, para que
 * subir o fusionar la rama no lo publique) o la carpeta de retenidos (el árbol entero).
 */
function heldWhere(back: HandoffReturn) {
  if (back.branch && back.sensitiveRef) {
    return <>Se quedaron en la rama <code className="text-[0.78125rem]">{back.branch}</code> (los que suelen llevar secretos, solo en <code className="text-[0.78125rem]">{back.sensitiveRef}</code>)</>;
  }
  if (back.branch) return <>Se quedaron en la rama <code className="text-[0.78125rem]">{back.branch}</code></>;
  if (back.heldDir) return <>Se quedaron en la carpeta <code className="text-[0.78125rem]">{back.heldDir}</code>, fuera del proyecto,</>;
  return <>El servidor los borró y aquí siguen como estaban,</>;
}

/** Cómo quedó el servidor, en llano. */
export function serverText(back: HandoffReturn): string {
  if (back.kept) return "El servidor se quedó como estaba: el trabajo sigue en Inicio → Trabajando en tu servidor; tráelo otra vez para traer lo nuevo y limpiarlo.";
  if (back.cleaned && back.keepAuth) return "El servidor quedó sin carpeta de trabajo ni conversación. Tu llave sigue en esa cuenta del servidor: quítala de ella allí cuando ya no la necesites.";
  if (back.cleaned) return "El servidor quedó limpio: sin carpeta de trabajo, sin conversación y sin llave.";
  return "El servidor se quedó como estaba.";
}

/**
 * Lo que hay que saber de una vuelta además de los archivos: lo que se quedó sin escribirse aquí, en la rama de vuelta
 * o en la carpeta de retenidos (ignorado aquí, .gitignore, con secretos, enlaces o submódulos), qué pasó con la
 * memoria nueva del proyecto y los avisos.
 */
export function BackNotes({ back }: { back: HandoffReturn }) {
  return (
    <>
      {back.held.length > 0 && (
        <Callout tone="warn" title="No se escribieron aquí">
          <p className="text-[0.8125rem]">{heldWhere(back)} sin escribirse (aquí están ignorados, son un .gitignore, suelen llevar secretos o son enlaces o submódulos). Míralos allí antes de copiar nada:</p>
          <ul className="flex flex-col gap-0.5">{back.held.map((f) => <li key={f}><code className="text-[0.78125rem]">{f}</code></li>)}</ul>
        </Callout>
      )}
      {back.memory === "installed" && (
        <Callout tone="warn" title="Se trajo la memoria nueva del proyecto">
          <p className="text-[0.8125rem]">Se cargará en tus próximas conversaciones de este proyecto: revísala.</p>
        </Callout>
      )}
      {back.memory === "skipped" && <Callout title="La memoria nueva no se trajo"><p className="text-[0.8125rem]">Todo lo demás sí está aquí.</p></Callout>}
      {back.warnings.length > 0 && <Callout tone="warn" plain><LineList lines={back.warnings} /></Callout>}
    </>
  );
}
