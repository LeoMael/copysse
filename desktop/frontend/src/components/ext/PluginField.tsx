import { CheckField } from "../form/CheckField";

/**
 * Una skill cuya carpeta es también un plugin puede ejecutar código al abrir una sesión, sin usarla: no se instala si no se
 * marca esto, y se confirma aparte. Solo se ofrece si alguna lo es.
 */
export function PluginField({ exts, checked, onChange }: { exts: { name: string; plugin: boolean }[]; checked: boolean; onChange: (on: boolean) => void }) {
  const names = exts.filter((x) => x.plugin).map((x) => x.name);
  if (names.length === 0) return null;
  return (
    <CheckField label="Instalar también las que son plugins" checked={checked} onChange={onChange}
      hint={`${names.join(", ")}: pueden ejecutar código al abrir una sesión, sin usarlas. Sin marcar, no se instalan; marcado, verás qué ejecutan y lo confirmarás.`} />
  );
}
