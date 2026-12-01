// Capturas de cada pantalla con el puente simulado (`--mode mock`), en claro y en oscuro, a 1280×800
// (o al tamaño de --size, p. ej. 960x640, para revisar ventanas pequeñas).
// Uso: npm run screenshots [-- --out <carpeta>] [-- --only <nombre>[,<nombre>…]] [-- --size <ancho>x<alto>]
// Requiere Chromium de Playwright: npx playwright install chromium
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";
import { build, preview } from "vite";

const ROOT = resolve(fileURLToPath(new URL("..", import.meta.url)));
const DEFAULT_OUT = join(tmpdir(), "copysse-capturas");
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
const tab = (name) => async (page) => page.getByRole("tab", { name, exact: true }).click();
const pick = (group, name) => async (page) => page.getByRole("radiogroup", { name: group }).getByRole("radio", { name }).click();
const wait = (ms) => async (page) => page.waitForTimeout(ms);
const type = (label, text) => async (page) => page.getByLabel(label, { exact: true }).fill(text);
const drop = (name) => async (page) => page.evaluate((file) => {
  const dt = new DataTransfer();
  dt.items.add(new File(["x"], file));
  document.querySelector("[data-testid=dropzone]").dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true }));
}, name);

// «Qué» son casillas y conversaciones llega marcada.
const only = (what) => [nav("Llevar"), wait(300), click("checkbox", what), click("checkbox", "Conversaciones"), wait(300)];
const account = only("Cuenta");
const accountFile = [...account, pick("A dónde llevarlo", /^Archivo/), wait(300)];
const phrase = [type("Frase de paso", "frase de paso larga"), type("Repite la frase de paso", "frase de paso larga")];
const delivery = [type("Frase de entrega", "frase de entrega larga"), type("Repite la frase de entrega", "frase de entrega larga")];
const several = [nav("Llevar"), wait(400), click("checkbox", "Cuenta"), wait(400), click("checkbox", /Migrar el login/), click("checkbox", /Arreglar tests/), click("button", "Hecho (Cuáles)")];
const accept = [click("checkbox", "Entiendo el riesgo"), click("button", "Sí, continuar"), wait(1500)];
const chatsFile = [nav("Llevar"), wait(400), pick("A dónde llevarlo", /^Archivo/), wait(300)];
const accounts = [nav("Gestión"), tab("Cuentas"), wait(300)];
const fromFile = [nav("Traer"), wait(300), tab("De un archivo"), click("button", "Elegir archivo…"), wait(500)];
const chats = [nav("Gestión"), wait(500)];
const serverTab = (name) => [nav("Servidor"), wait(300), tab(name), wait(700)];

const skills = [nav("Gestión"), tab("Skills"), wait(600)];
const sendSkill = [...skills, click("button", /^Enviar «desplegar» de Claude Code \(mael@example/), wait(500)];

/** Cada captura: nombre y pasos desde Inicio. `full`: la pantalla entera, aunque no quepa en la ventana. */
const SHOTS = [
  // Las seis pantallas y sus pestañas.
  ["01-inicio", [wait(400)], { full: true }],
  ["02-gestion-conversaciones", [nav("Gestión")]],
  ["03-gestion-skills", [...skills], { full: true }],
  ["04-gestion-cuentas", accounts],
  ["05-llevar-conversaciones", [nav("Llevar"), wait(500), click("checkbox", /Migrar el login/), click("checkbox", /Arreglar tests/)], { full: true }],
  ["06-llevar-conversaciones-archivo", [...chatsFile, click("checkbox", /Migrar el login/), click("button", "Hecho (Cuáles)")], { full: true }],
  ["07-llevar-skills", [...sendSkill, click("checkbox", "revisar-pr")], { full: true }],
  ["08-llevar-cuenta", account, { full: true }],
  ["09-llevar-cuenta-archivo", [...accountFile, ...phrase], { full: true }],
  ["09b-llevar-cuenta-sin-frase", [...account, click("checkbox", /^Proteger con una frase extra/)], { full: true }],
  ["10-llevar-cuenta-ssh", [...account, pick("A dónde llevarlo", /SSH/)], { full: true }],
  ["11-traer-servidor", [nav("Traer"), wait(700)], { full: true }],
  ["12-traer-servidor-skills", [nav("Traer"), wait(300), pick("Qué traer", /^Skills/)]],
  ["13-traer-servidor-cuenta", [nav("Traer"), wait(300), pick("Qué traer", /^Cuenta/), wait(500)], { full: true }],
  ["14-traer-archivo", [nav("Traer"), wait(300), tab("De un archivo")]],
  ["15-servidor-sesiones", serverTab("Sesiones"), { full: true }],
  ["16-servidor-conversaciones", serverTab("Conversaciones"), { full: true }],
  ["17-servidor-skills", serverTab("Skills")],
  ["18-servidor-cuentas", serverTab("Cuentas")],
  ["19-servidor-estado", serverTab("Estado"), { full: true }],
  ["20-servidor-grupos", serverTab("Grupos"), { full: true }],
  ["21-este-equipo", [nav("Este equipo"), wait(400)], { full: true }],
  // Las acciones que ocupan la pantalla: pasar y traer trabajo, preparar un servidor, grupos.
  ["30-pasar-trabajo", [nav("Servidor"), wait(500), click("button", "Pasar un trabajo al servidor"), wait(700)], { full: true }],
  ["31-traer-trabajo", [nav("Servidor"), wait(500), click("button", /^Traer de vuelta/), wait(500)], { full: true }],
  ["32-anadir-servidor", [...serverTab("Estado"), click("button", "Añadir servidor")], { full: true }],
  ["33-crear-grupo", [...serverTab("Grupos"), click("button", "Crear grupo")], { full: true }],
  ["34-unirme-grupo", [...serverTab("Grupos"), click("button", "Unirme a un grupo")], { full: true }],
  ["35-servidor-solo-aqui", [...serverTab("Conversaciones"), click("button", /^Solo aquí/)]],
  // Llevar varias cosas a la vez y su resultado.
  ["36-llevar-varias", [...several, ...delivery], { full: true }],
  ["37-llevar-varias-hecho", [...several, ...delivery, click("button", "Subir todo a vps"), wait(1500), click("button", "Sí"), wait(1500), ...accept, ...accept], { full: true }],
  ["38-llevar-varias-cancelada", [...several, ...delivery, click("button", "Subir todo a vps"), wait(1500), click("button", "No"), wait(800), click("button", "Cerrar")], { full: true }],
  ["39-equipo-nombre", [nav("Este equipo"), wait(400), click("button", "Cambiar el nombre…")]],
  // Detalles de cada flujo.
  ["40-cuentas-anadir", [...accounts, click("button", "Añadir cuentas"), click("button", "Una más")]],
  ["41-cuentas-menu", [...accounts, click("button", "Más acciones para mael@empresa.example")]],
  ["42-cuentas-tarjetas", [...accounts, click("button", "Tarjetas"), wait(300)]],
  ["43-cuentas-sesion-cerrada", [...accounts, click("button", /^Codex/), wait(400), click("button", "¿Qué hago?")]],
  ["44-cuenta-llave", [...accountFile, click("button", "Cambiar (Cómo llevarla)"), click("radio", /Llave de acceso/)], { full: true }],
  ["45-cuenta-exito", [...accountFile, ...phrase, click("button", "Crear archivo cifrado"), wait(1500)]],
  ["46-selector-cuenta", [...chatsFile, click("combobox", "Cuenta")]],
  ["47-conversaciones-vacio", [...chatsFile, type("Buscar", "nada de nada"), wait(500)]],
  ["48-conversaciones-exito", [...chatsFile, click("checkbox", /Migrar el login/), click("button", /^Crear archivo con/), wait(1500), click("button", "Sí"), wait(1200)]],
  ["49-archivo-conversaciones", fromFile, { full: true }],
  ["50-archivo-otra-carpeta", [...fromFile, click("radio", /En otra carpeta/)], { full: true }],
  ["51-archivo-exito", [...fromFile, click("button", /^Traer \d/), wait(1500), click("button", "Sí"), wait(1500)], { full: true }],
  // Diálogos de operación.
  ["60-dialogo-peligro", [...accounts, click("button", "Más acciones para mael@empresa.example"), click("menuitem", "Quitar…"),
    click("button", "Continuar…"), wait(1400)]],
  ["61-dialogo-plan", [...chatsFile, click("checkbox", /Migrar el login/), click("button", /^Crear archivo con/), wait(1500)]],
  // Soltar un archivo (el simulado lo lee por su nombre): destino tomado del paquete → pregunta de peligro.
  ["62-dialogo-peligro-traer", [drop("sesiones-otro-equipo.copysse"), wait(900), click("button", /^Traer \d/), wait(1000)]],
  ["63-dialogo-borrar-servidor", [...serverTab("Conversaciones"), click("button", "Borrar del servidor «Revisar el despliegue en producción»"), wait(1200)]],
  // Skills: comparar, ver, copiar, varias, papelera, secretos, traer y el servidor.
  // Conversaciones: ver, continuar, limpiar, papelera y el chat del servidor.
  ["120-chats-ver", [...chats, click("button", "Ver «Migrar el login a OAuth»"), wait(600), click("button", /^3 pasos/)]],
  ["121-chats-marcadas", [...chats, click("checkbox", "Marcar «Arreglar tests de pagos»"), click("checkbox", "Marcar «Migrar el login a OAuth»")]],
  ["122-chats-enviar", [...chats, click("button", "Enviar «Arreglar tests de pagos»")]],
  ["123-chats-continuar", [...chats, click("button", /^Más acciones para «Refactor/), click("menuitem", "Continuar…")]],
  ["124-chats-limpiar", [...chats, click("button", "Limpiar las que no uso…")]],
  ["125-chats-papelera", [...chats, click("button", "Más acciones para «Modo oscuro y variables CSS»"), click("menuitem", "Borrar…"), wait(1200), click("button", "Sí"), wait(1000),
    click("button", "Cerrar"), wait(400), click("button", /^Papelera/)]],
  ["126-chats-sin-leer", [...chats, click("button", "Ver «Prototipo de agente»"), wait(400)]],
  ["127-servidor-chat", [...serverTab("Conversaciones"), click("button", "Ver «Refactor del router»"), wait(600)]],
  ["128-sesion-ver", [...serverTab("Sesiones"), click("button", "Ver tienda"), wait(800)]],
  ["129-sesion-parar", [...serverTab("Sesiones"), click("button", "Parar tienda"), wait(1200)]],
  ["130-sesion-entrar", [...serverTab("Sesiones"), click("button", "Entrar en tienda")]],
  ["70-skills-comparar", [...skills, click("button", "Comparar cuentas")]],
  ["71-skills-ver", [...skills, click("button", /^Ver «desplegar» de Claude Code \(mael@example/), wait(500)]],
  ["72-skills-copiar", [...skills, click("button", /^Copiar «desplegar» de Claude Code \(mael@example/), wait(400)]],
  ["73-skills-marcadas", [...skills, click("checkbox", /^Marcar «resumen»/), click("checkbox", /^Marcar «pdf»/), click("checkbox", /^Marcar «migraciones»/)]],
  ["74-skills-papelera", [...skills, click("button", /^Borrar «resumen»/), wait(900), click("button", "Sí"), wait(900), click("button", "Cerrar"), click("button", /^Papelera/)]],
  ["75-skills-archivo-secretos", [...sendSkill, pick("A dónde llevarlo", /^Archivo/), click("checkbox", "Con los secretos")], { full: true }],
  ["76-skills-traer", [nav("Traer"), wait(300), pick("Qué traer", /^Skills/), wait(600), click("checkbox", "desplegar"), click("checkbox", "traducir")], { full: true }],
  ["77-skills-traer-archivo", [drop("extensiones-claude-20261130-1000.copysse"), wait(900)], { full: true }],
  ["78-skills-traer-archivo-codigo", [drop("extensiones-claude-20261130-1000.copysse"), wait(900), click("button", "Instalar skills"), wait(1200)]],
  ["79-servidor-skill-ver", [...serverTab("Skills"), click("button", "Ver «desplegar»"), wait(600)]],
  ["80-servidor-skill-bajar", [...serverTab("Skills"), click("button", "Bajar «desplegar»"), click("radio", /^Elegir la cuenta/)]],
  ["81-servidor-skill-borrar", [...serverTab("Skills"), click("button", "Borrar del servidor «traducir»"), wait(1200)]],
];

/** Cuántas páginas a la vez. */
const PARALLEL = 4;

/** Nada se desplaza de lado: ni la ventana ni la pantalla. */
const scrollsSideways = (page) => page.evaluate(() => [document.documentElement, document.querySelector("main")].some((el) => el && el.scrollWidth > el.clientWidth));

async function shot(context, url, scheme, [name, steps, opts = {}]) {
  const page = await context.newPage();
  try {
    await page.goto(url);
    await page.getByRole("heading", { name: "Inicio", level: 1 }).waitFor();
    await page.waitForTimeout(500);
    for (const step of steps) { await step(page); await page.waitForTimeout(350); }
    await page.waitForTimeout(600);
    const file = join(OUT, `${name}-${scheme}.png`);
    if (opts.full) {
      // El contenido se desplaza dentro de <main>: se agranda la ventana a su alto para verlo entero.
      const extra = await page.evaluate(() => { const m = document.querySelector("main"); return m ? m.scrollHeight - m.clientHeight : 0; });
      await page.setViewportSize({ width: SIZE.width, height: SIZE.height + extra });
    }
    await page.screenshot({ path: file });
    console.log(file, (await scrollsSideways(page)) ? "¡DESPLAZAMIENTO HORIZONTAL!" : "");
  } catch (e) {
    process.exitCode = 1;
    console.error(`${name}-${scheme}: ${String(e).split("\n")[0]}`);
  } finally {
    await page.close();
  }
}

async function shoot(browser, url, scheme) {
  const context = await browser.newContext({ viewport: SIZE, colorScheme: scheme, deviceScaleFactor: 1, locale: "es-ES" });
  context.setDefaultTimeout(10_000);
  const queue = SHOTS.filter(([name]) => !ONLY || ONLY.split(",").some((o) => name.includes(o)));
  const worker = async () => { for (let next = queue.shift(); next; next = queue.shift()) await shot(context, url, scheme, next); };
  await Promise.all(Array.from({ length: PARALLEL }, worker));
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
