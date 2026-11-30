// Capturas de cada pantalla con el puente simulado (`--mode mock`), en claro y en oscuro, a 1280×800
// (o al tamaño de --size, p. ej. 960x640, para revisar ventanas pequeñas).
// Uso: npm run screenshots [-- --out <carpeta>] [-- --only <nombre>] [-- --size <ancho>x<alto>]
// Requiere Chromium de Playwright: npx playwright install chromium
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";
import { build, preview } from "vite";

const ROOT = resolve(fileURLToPath(new URL("..", import.meta.url)));
const DEFAULT_OUT = "/tmp/claude-1000/-home-mael-LEO-Projects-CLAUDE-COPY/9e67ef65-d1df-4f72-a902-f9b3c3710fdb/scratchpad/shots";
const arg = (name) => { const i = process.argv.indexOf(`--${name}`); return i > 0 ? process.argv[i + 1] : undefined; };
const OUT = resolve(arg("out") ?? process.env.SHOTS_DIR ?? DEFAULT_OUT);
const ONLY = arg("only");
const SIZE = parseSize(arg("size") ?? "1280x800");

/** "960x640" → { width: 960, height: 640 }. */
function parseSize(text) {
  const m = /^(\d+)x(\d+)$/.exec(text);
  if (!m) throw new Error(`--size debe ser <ancho>x<alto> (p. ej. 960x640), no «${text}»`);
  return { width: Number(m[1]), height: Number(m[2]) };
}

const nav = (label) => async (page) => page.getByRole("navigation").getByRole("button", { name: label, exact: true }).click();
const click = (role, name) => async (page) => page.getByRole(role, { name }).first().click();
const wait = (ms) => async (page) => page.waitForTimeout(ms);
const type = (label, text) => async (page) => page.getByLabel(label, { exact: true }).fill(text);

/** Cada captura: nombre y pasos desde Inicio. */
const SHOTS = [
  ["01-home", []],
  ["02-import-file", [nav("Importar archivo")]],
  ["03-send-account", [nav("Llevar mi cuenta")]],
  ["04-send-account-token", [nav("Llevar mi cuenta"), wait(300), click("button", "Cambiar (Cómo llevarla)"), click("radio", /Llave de acceso/),
    click("button", "Hecho (Cómo llevarla)")]],
  // «Copiar mi sesión» con la frase escrita: el apartado del destino, hecho, y la barra dice que todo está listo.
  ["05-send-account-copy", [nav("Llevar mi cuenta"), wait(300), type("Frase de paso", "frase de paso larga"),
    type("Repite la frase de paso", "frase de paso larga")]],
  ["06-receive-account", [nav("Traer mi cuenta"), click("button", "Elegir archivo…")]],
  ["07-receive-chats", [nav("Traer conversaciones"), click("button", "Elegir archivo…")]],
  ["08-send-chats", [nav("Llevar conversaciones"), wait(400), click("checkbox", /Migrar el login/), click("checkbox", /Arreglar tests/)]],
  ["09-accounts", [nav("Mis cuentas"), wait(300)]],
  ["10-accounts-add", [nav("Mis cuentas"), click("button", "Añadir cuentas"), click("button", "Una más")]],
  ["11-accounts-menu", [nav("Mis cuentas"), wait(300), click("button", "Más acciones para mael@empresa.example")]],
  ["12-doctor", [nav("Diagnóstico")]],
  ["13-setup", [nav("Preparar este equipo")]],
  ["14-dialog-danger", [nav("Mis cuentas"), wait(300), click("button", "Más acciones para mael@empresa.example"), click("menuitem", "Quitar…"),
    click("button", "Continuar…"), wait(1400)]],
  ["15-dialog-choose", [nav("Traer mi cuenta"), click("button", "Elegir archivo…"), wait(500), type("Frase de paso", "frase de paso larga"),
    click("button", "Instalar mi cuenta"), wait(1500)]],
  // Sin selector de herramienta arriba: la cuenta (de cualquier herramienta, agrupadas) se elige en cada pantalla.
  ["16-account-picker", [nav("Llevar conversaciones"), wait(400), click("combobox", "Cuenta")]],
  // Página entera (más alta que la ventana) para revisar el final de los formularios largos.
  ["17-send-account-token-full", [nav("Llevar mi cuenta"), wait(300), click("button", "Cambiar (Cómo llevarla)"), click("radio", /Llave de acceso/)], { full: true }],
  // Filtrado por Codex y con «¿Qué hago?» abierto en la cuenta con la sesión cerrada.
  ["19-accounts-session-closed", [nav("Mis cuentas"), wait(300), click("button", /^Codex/), wait(400), click("button", "¿Qué hago?")]],
  ["18-send-account-done", [nav("Llevar mi cuenta"), wait(300),
    type("Frase de paso", "frase de paso larga"), type("Repite la frase de paso", "frase de paso larga"), click("button", "Crear archivo cifrado"), wait(1500)]],
  // Rediseño de las pantallas de llevar y traer (apartados numerados, asistente de conversaciones, diálogos y éxito).
  ["20-send-account-method", [nav("Llevar mi cuenta"), wait(300), click("button", "Cambiar (Cómo llevarla)")]],
  ["21-send-account-ssh", [nav("Llevar mi cuenta"), wait(300), click("button", "Enviar directo por SSH, sin archivo")], { full: true }],
  ["22-send-chats-step2", [nav("Llevar conversaciones"), wait(400), click("checkbox", /Migrar el login/), click("button", "Siguiente")]],
  ["23-send-chats-empty", [nav("Llevar conversaciones"), wait(400), type("Buscar", "nada de nada"), wait(500)]],
  ["24-send-chats-done", [nav("Llevar conversaciones"), wait(400), click("checkbox", /Migrar el login/), click("button", "Siguiente"),
    click("button", /^Crear archivo con/), wait(1500), click("button", "Sí"), wait(1200)]],
  ["25-receive-account-empty", [nav("Traer mi cuenta")]],
  ["26-receive-account-done", [nav("Traer mi cuenta"), click("button", "Elegir archivo…"), wait(500), type("Frase de paso", "frase de paso larga"),
    click("button", "Instalar mi cuenta"), wait(1500), click("button", "Continuar"), wait(1500), click("button", "No"), wait(1200)], { full: true }],
  ["27-receive-chats-other-folder", [nav("Traer conversaciones"), click("button", "Elegir archivo…"), wait(500), click("radio", /En otra carpeta/)], { full: true }],
  ["28-receive-chats-done", [nav("Traer conversaciones"), click("button", "Elegir archivo…"), wait(500), click("button", /^Traer \d/), wait(1500),
    click("button", "Sí"), wait(1500)], { full: true }],
  // Soltar un archivo (el simulado lo lee por su nombre): destino tomado del paquete → pregunta de peligro.
  ["29-dialog-danger-import", [nav("Traer conversaciones"), wait(200), async (page) => page.evaluate(() => {
    const dt = new DataTransfer();
    dt.items.add(new File(["x"], "sesiones-otro-equipo.copysse"));
    document.querySelector("[data-testid=dropzone]").dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true }));
  }), wait(700), click("button", /^Traer \d/), wait(1000)]],
  ["30-dialog-plan", [nav("Llevar conversaciones"), wait(400), click("checkbox", /Migrar el login/), click("button", "Siguiente"),
    click("button", /^Crear archivo con/), wait(1500)]],
  // Inicio entero: tareas, soltar archivo, tus cuentas (agrupadas) y este equipo.
  ["31-home-full", [wait(300)], { full: true }],
  // Mis cuentas en vista «Tarjetas» (la elección se recuerda; cada captura es una página nueva).
  ["32-accounts-cards", [nav("Mis cuentas"), wait(300), click("button", "Tarjetas"), wait(300)]],
  // Un asistente con su panel lateral «Resumen» (se ve con --size 1440x920 o más ancho).
  ["33-send-chats-aside", [nav("Llevar conversaciones"), wait(400), click("checkbox", /Migrar el login/), click("checkbox", /Arreglar tests/)]],
  // En tu servidor: los dos bloques y la confirmación de borrar lo que podría ser la única copia; Conversaciones, «Solo aquí».
  ["34-server-content", [nav("En tu servidor"), wait(600)], { full: true }],
  ["35-server-content-remove", [nav("En tu servidor"), wait(600), click("button", "Borrar del servidor «Revisar el despliegue en producción»"), wait(1200)]],
  ["36-hub-chats-local", [nav("Conversaciones en tu servidor"), wait(600), click("button", /^Solo aquí/)]],
];

async function shoot(browser, url, scheme) {
  const context = await browser.newContext({ viewport: SIZE, colorScheme: scheme, deviceScaleFactor: 1, locale: "es-ES" });
  for (const [name, steps, opts = {}] of SHOTS) {
    if (ONLY && !name.includes(ONLY)) continue;
    const page = await context.newPage();
    await page.goto(url);
    await page.getByRole("heading", { name: "¿Qué quieres hacer?" }).waitFor();
    await page.waitForTimeout(500);
    for (const step of steps) { await step(page); await page.waitForTimeout(350); }
    await page.waitForTimeout(600);
    const file = join(OUT, `${name}-${scheme}.png`);
    await page.screenshot({ path: file, fullPage: false });
    if (opts.full) {
      // El contenido se desplaza dentro de <main>: se agranda la ventana a su alto para verlo entero.
      const height = await page.evaluate(() => document.querySelector("main")?.scrollHeight ?? 0);
      await page.setViewportSize({ width: SIZE.width, height: Math.max(SIZE.height, height + 52) });
      await page.screenshot({ path: file });
    }
    console.log(file);
    await page.close();
  }
  await context.close();
}

/** El Chromium de Playwright; si aún no está instalado, el Chrome del sistema (mismo motor). */
async function launch() {
  try {
    return await chromium.launch();
  } catch (e) {
    console.warn(`Chromium de Playwright no disponible (${String(e).split("\n")[0]}); uso el Chrome del sistema.`);
    return chromium.launch({ channel: "chrome" });
  }
}

const outDir = mkdtempSync(join(tmpdir(), "copysse-mock-"));
try {
  await build({ root: ROOT, mode: "mock", logLevel: "warn", build: { outDir, emptyOutDir: true } });
  const server = await preview({ root: ROOT, mode: "mock", logLevel: "warn", build: { outDir }, preview: { port: 4179, strictPort: false } });
  const url = server.resolvedUrls?.local[0] ?? "http://localhost:4179/";
  mkdirSync(OUT, { recursive: true });
  const browser = await launch();
  try {
    for (const scheme of ["light", "dark"]) await shoot(browser, url, scheme);
  } finally {
    await browser.close();
    await server.close();
  }
} finally {
  rmSync(outDir, { recursive: true, force: true });
}
