// Copiar al portapapeles: en Wails, su runtime; en el navegador, la API estándar.
export async function copyText(text: string): Promise<void> {
  const wails = window.runtime?.ClipboardSetText;
  if (wails) {
    if (!(await wails(text))) throw new Error("No se pudo copiar.");
    return;
  }
  await navigator.clipboard.writeText(text);
}
