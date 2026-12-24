// Capturas de cada pantalla con el puente simulado (`--mode mock`) a 1280×800, en claro y en oscuro, y comprobación de
// que nada se desplaza de lado ni se corta y de que en ventanas grandes (≥ 1920) se usa el ancho: si no, termina con error.
// Uso: npm run screenshots [-- --out <carpeta>] [-- --only <nombre>[,…]] [-- --size <ancho>x<alto>] [-- --schemes light,dark]
//      npm run screenshots -- --sizes all|<ancho>x<alto>[,…]   cada tamaño en su carpeta, tal como se ve en la ventana
// Requiere Chromium de Playwright: npx playwright install chromium
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";
import { build, preview } from "vite";
import { problems } from "./layout-checks.mjs";

const ROOT = resolve(fileURLToPath(new URL("..", import.meta.url)));
const DEFAULT_OUT = join(tmpdir(), "copysse-capturas");
const arg = (name) => { const i = process.argv.indexOf(`--${name}`); return i > 0 ? process.argv[i + 1] : undefined; };
const OUT = resolve(arg("out") ?? process.env.SHOTS_DIR ?? DEFAULT_OUT);
const ONLY = arg("only");
const SCHEMES = (arg("schemes") ?? "light,dark").split(",");
/** De un móvil a 4K. */
const ALL_SIZES = "390x844,960x640,1280x800,1440x920,1920x1080,2560x1440,3840x2160";
const MANY = arg("sizes");
const SIZES = (MANY === "all" ? ALL_SIZES : MANY ?? arg("size") ?? "1280x800").split(",").map(parseSize);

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
const chats = [nav("Gestión"), tab("Conversaciones"), wait(500)];
const serverTab = (name) => [nav("Servidor"), wait(300), tab(name), wait(700)];

const connect = [...serverTab("Estado"), click("button", "Conectar otro"), wait(400)];

const skills = [nav("Gestión"), tab("Skills"), wait(600)];
const sendSkill = [...skills, click("button", /^Enviar «desplegar» de Claude Code \(claude · mael@example/), wait(500)];

/** Cada captura: nombre y pasos desde Inicio. `full`: la pantalla entera, aunque no quepa en la ventana. */
const SHOTS = [
  // Las seis pantallas y sus pestañas.
  ["01-inicio", [wait(400)], { full: true }],
  ["02-gestion-conversaciones", chats],
  ["03-gestion-skills", [...skills], { full: true }],
  ["01b-inicio-antigravity", [wait(400), click("button", /^Consultar lo que le queda a agy · cuenta principal/),
    click("button", /^Consultar lo que le queda a agy2/), wait(900)], { full: true }],
  ["04-gestion-cuentas", accounts, { full: true }],
  ["04b-gestion-cuentas-tarjetas", [...accounts, click("button", "Tarjetas"), wait(300),
    click("button", /^Consultar lo que le queda a agy · cuenta principal/), wait(900)], { full: true }],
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
  ["14b-servidor-resumen", serverTab("Resumen"), { full: true }],
  ["14c-servidor-workspaces", serverTab("Workspaces"), { full: true }],
  ["14d-servidor-selector", [...serverTab("Resumen"), click("button", /^Servidor vps/)]],
  ["14e-workspace-nuevo", [...serverTab("Workspaces"), click("button", "Crear un workspace"), type("Nombre", "abierto"), click("radio", /^Sin cifrar/)]],
  ["14f-workspace-abrir", [...serverTab("Workspaces"), click("button", "Abrir «trabajo» con tu frase")]],
  ["14h-workspace-codigo", [...serverTab("Workspaces"), click("button", "Dar acceso a otro equipo a «personal»"), wait(300)]],
  ["14i-workspace-abrir-codigo", [...serverTab("Workspaces"), click("button", "Abrir «trabajo» con tu frase"), click("button", "Tengo un código de otro equipo")]],
  ["14j-workspace-recuperacion", [...serverTab("Workspaces"), click("button", "Crear un workspace"), type("Nombre", "casa"), click("radio", /^Con un código/)]],
  ["14k-usar-en-el-servidor", [...serverTab("Conversaciones"), wait(300), click("button", "Usar en el servidor «Refactor del router»")]],
  ["14g-suelto-bajar", [...serverTab("Workspaces"), click("button", "Bajar «para el portátil»")]],
  ["15-servidor-sesiones", serverTab("Sesiones"), { full: true }],
  ["16-servidor-conversaciones", serverTab("Conversaciones"), { full: true }],
  ["17-servidor-skills", serverTab("Skills")],
  ["18-servidor-cuentas", serverTab("Cuentas")],
  ["19-servidor-estado", serverTab("Estado"), { full: true }],
  ["20-servidor-grupos", serverTab("Grupos"), { full: true }],
  ["21-este-equipo", [nav("Este equipo"), wait(400)], { full: true }],
  ["22-ajustes", [nav("Ajustes"), wait(300)], { full: true }],
  // Las acciones que ocupan la pantalla: pasar y traer trabajo, preparar un servidor, grupos.
  ["30-pasar-trabajo", [...serverTab("Sesiones"), click("button", "Pasar un trabajo al servidor"), wait(700)], { full: true }],
  ["31-traer-trabajo", [...serverTab("Sesiones"), click("button", /^Traer de vuelta/), wait(500)], { full: true }],
  ["32-conectar-servidor", connect, { full: true }],
  ["32b-conectar-contrasena", [...connect, click("button", /^casa/), click("radio", /^Con contraseña/), type("Contraseña del servidor", "contraseña larga")], { full: true }],
  ["32c-conectar-huella", [...connect, type("Equipo", "nas.lan"), type("Usuario", "mael"), click("button", "Conectar"), wait(900)]],
  ["32d-conectar-hecho", [...connect, click("button", /^casa/), click("radio", /^Con contraseña/), type("Contraseña del servidor", "contraseña larga"),
    click("button", "Conectar"), wait(1800)], { full: true }],
  ["32e-preparar-usuario", [...connect, click("button", "Preparar un usuario dedicado")], { full: true }],
  ["33-crear-grupo", [...serverTab("Grupos"), click("button", "Crear grupo")], { full: true }],
  ["34-unirme-grupo", [...serverTab("Grupos"), click("button", "Unirme a un grupo")], { full: true }],
  ["35-servidor-solo-aqui", [...serverTab("Conversaciones"), click("button", /^Solo aquí/)]],
  // Llevar varias cosas a la vez y su resultado.
  ["35b-llevar-sin-cifrar", [nav("Llevar"), wait(500), click("checkbox", /Migrar el login/), click("button", "notas"), wait(300)], { full: true }],
  ["35c-llevar-suelto", [nav("Llevar"), wait(500), click("checkbox", /Migrar el login/), click("button", "Suelto"), wait(300)], { full: true }],
  ["36-llevar-varias", [...several, ...delivery], { full: true }],
  ["37-llevar-varias-hecho", [...several, ...delivery, click("button", "Subir todo a vps"), wait(1500), click("button", "Sí"), wait(1500), ...accept, ...accept], { full: true }],
  ["38-llevar-varias-cancelada", [...several, ...delivery, click("button", "Subir todo a vps"), wait(1500), click("button", "No"), wait(800), click("button", "Cerrar")], { full: true }],
  ["39-equipo-nombre", [nav("Este equipo"), wait(400), click("button", "Cambiar el nombre…")]],
  // Detalles de cada flujo.
  ["40-cuentas-anadir", [...accounts, click("button", "Añadir cuentas"), click("button", "Una más")]],
  ["41-cuentas-menu", [...accounts, click("button", "Más acciones para claude-trabajo · mael@empresa.example")]],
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
  ["60-dialogo-peligro", [...accounts, click("button", "Más acciones para claude-trabajo · mael@empresa.example"), click("menuitem", "Quitar…"),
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
  ["71-skills-ver", [...skills, click("button", /^Ver «desplegar» de Claude Code \(claude · mael@example/), wait(500)]],
  ["72-skills-copiar", [...skills, click("button", /^Copiar «desplegar» de Claude Code \(claude · mael@example/), wait(400)]],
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

async function shot(context, url, dir, size, scheme, [name, steps, opts = {}]) {
  const page = await context.newPage();
  const fail = (text) => { process.exitCode = 1; console.error(`${size.width}x${size.height} ${name}-${scheme}: ${text}`); };
  try {
    await page.goto(url);
    await page.getByRole("heading", { name: "Inicio", level: 1 }).waitFor();
    await page.waitForTimeout(500);
    for (const step of steps) { await step(page); await page.waitForTimeout(350); }
    await page.waitForTimeout(600);
    for (const text of await page.evaluate(problems)) fail(text);
    const file = join(dir, `${name}-${scheme}.png`);
    if (opts.full && !MANY) {
      // El contenido se desplaza por dentro: se agranda la ventana a su alto para verlo entero.
      const extra = await page.evaluate(() => Math.max(0, ...[...document.querySelectorAll("[data-page-scroll], [role=tabpanel]")].map((m) => m.scrollHeight - m.clientHeight)));
      await page.setViewportSize({ width: size.width, height: size.height + extra });
    }
    await page.screenshot({ path: file });
    if (!MANY) console.log(file);
  } catch (e) {
    fail(String(e).split("\n")[0]);
  } finally {
    await page.close();
  }
}

async function shoot(browser, url, size, scheme) {
  const dir = MANY ? join(OUT, `${size.width}x${size.height}`) : OUT;
  mkdirSync(dir, { recursive: true });
  const context = await browser.newContext({ viewport: size, colorScheme: scheme, deviceScaleFactor: 1, locale: "es-ES" });
  context.setDefaultTimeout(10_000);
  const queue = SHOTS.filter(([name]) => !ONLY || ONLY.split(",").some((o) => name.includes(o)));
  const worker = async () => { for (let next = queue.shift(); next; next = queue.shift()) await shot(context, url, dir, size, scheme, next); };
  await Promise.all(Array.from({ length: PARALLEL }, worker));
  await context.close();
}

/** Las mismas comprobaciones al redimensionar en vivo, sin recargar: con cada pantalla abierta, de 4K a móvil y vuelta. */
async function resizeLive(browser, url) {
  const context = await browser.newContext({ viewport: SIZES[0], locale: "es-ES" });
  context.setDefaultTimeout(10_000);
  const shots = SHOTS.filter(([name]) => /^(0[1-8]|1[1-9]|20|21|71|120|127|128)/.test(name) && (!ONLY || ONLY.split(",").some((o) => name.includes(o))));
  const steps = [...SIZES].reverse().concat([{ width: 1100, height: 700 }, { width: 1500, height: 900 }, { width: 720, height: 520 }, { width: 360, height: 640 }], SIZES);
  for (const [name, actions] of shots) {
    const page = await context.newPage();
    try {
      await page.setViewportSize(steps[0]);
      await page.goto(url);
      await page.getByRole("heading", { name: "Inicio", level: 1 }).waitFor();
      for (const step of actions) { await step(page); await page.waitForTimeout(300); }
      for (const size of steps) {
        await page.setViewportSize(size);
        await page.waitForTimeout(500);
        for (const text of await page.evaluate(problems)) { process.exitCode = 1; console.error(`al pasar a ${size.width}x${size.height}, ${name}: ${text}`); }
      }
    } catch (e) {
      process.exitCode = 1;
      console.error(`redimensionar ${name}: ${String(e).split("\n")[0]}`);
    } finally {
      await page.close();
    }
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
  const browser = await launch();
  try {
    for (const size of SIZES) for (const scheme of SCHEMES) await shoot(browser, url, size, scheme);
    if (MANY === "all") await resizeLive(browser, url);
  } finally {
    await browser.close();
    await server.close();
  }
} finally {
  rmSync(outDir, { recursive: true, force: true });
}
