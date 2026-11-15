// Capturas de cada pantalla con el puente simulado (`--mode mock`), en claro y en oscuro, a 1280×800.
// Uso: npm run screenshots [-- --out <carpeta>] [-- --only <nombre>]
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

const nav = (label) => async (page) => page.getByRole("navigation").getByRole("button", { name: label, exact: true }).click();
const click = (role, name) => async (page) => page.getByRole(role, { name }).first().click();
const wait = (ms) => async (page) => page.waitForTimeout(ms);
const type = (label, text) => async (page) => page.getByLabel(label, { exact: true }).fill(text);

/** Cada captura: nombre y pasos desde Inicio. */
const SHOTS = [
  ["01-home", []],
  ["02-import-file", [nav("Importar archivo")]],
  ["03-send-account", [nav("Llevar mi cuenta")]],
  ["04-send-account-token", [nav("Llevar mi cuenta"), wait(300), click("button", "Opciones avanzadas (requieren navegador)"), click("radio", /Llave de acceso/)]],
  ["05-send-account-copy", [nav("Llevar mi cuenta"), wait(300)]],
  ["06-receive-account", [nav("Traer mi cuenta"), click("button", "Elegir archivo…")]],
  ["07-receive-chats", [nav("Traer conversaciones"), click("button", "Elegir archivo…")]],
  ["08-send-chats", [nav("Llevar conversaciones"), wait(400), click("checkbox", /Migrar el login/)]],
  ["09-accounts", [nav("Mis cuentas")]],
  ["10-accounts-add", [nav("Mis cuentas"), click("button", "Añadir cuentas"), click("button", "Una más")]],
  ["11-accounts-menu", [nav("Mis cuentas"), wait(300), click("button", "Más acciones para mael@empresa.example")]],
  ["12-doctor", [nav("Diagnóstico")]],
  ["13-setup", [nav("Preparar este equipo")]],
  ["14-dialog-danger", [nav("Mis cuentas"), wait(300), click("button", "Más acciones para mael@empresa.example"), click("menuitem", "Quitar…"),
    click("button", "Continuar…"), wait(1400)]],
  ["15-dialog-choose", [nav("Traer mi cuenta"), click("button", "Elegir archivo…"), wait(500), type("Frase de paso", "frase de paso larga"),
    click("button", "Instalar"), wait(1500)]],
  ["16-tool-switcher", [click("combobox", "Herramienta")]],
  // Página entera (más alta que la ventana) para revisar el final de los formularios largos.
  ["17-send-account-token-full", [nav("Llevar mi cuenta"), wait(300), click("button", "Opciones avanzadas (requieren navegador)"), click("radio", /Llave de acceso/)], { full: true }],
  ["19-accounts-session-closed", [nav("Mis cuentas"), wait(300), click("combobox", "Herramienta"), click("option", /Codex/), wait(400)]],
  ["18-send-account-done", [nav("Llevar mi cuenta"), wait(300),
    type("Frase de paso", "frase de paso larga"), type("Repite la frase de paso", "frase de paso larga"), click("button", "Crear archivo"), wait(1500)]],
];

async function shoot(browser, url, scheme) {
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, colorScheme: scheme, deviceScaleFactor: 1, locale: "es-ES" });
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
      const height = await page.evaluate(() => document.querySelector("main")?.scrollHeight ?? 800);
      await page.setViewportSize({ width: 1280, height: Math.max(800, height + 52) });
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
