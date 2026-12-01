// Lo que una captura no puede tener. Se ejecuta dentro de la página (page.evaluate): sin dependencias.

/** Problemas de la pantalla que se ve ahora, en una línea cada uno. */
export function problems() {
  const out = [];
  const visible = (el) => { const r = el.getBoundingClientRect(); return r.width > 2 && r.height > 2 && getComputedStyle(el).visibility !== "hidden"; };
  const name = (el) => `<${el.tagName.toLowerCase()}> «${(el.getAttribute("aria-label") ?? el.textContent ?? "").trim().replace(/\s+/g, " ").slice(0, 50)}»`;
  const dialog = document.querySelector("[role=dialog]");
  const scope = dialog ?? document.body;

  // Nada se desplaza de lado (salvo la tabla de comparar, que tiene su propia barra).
  for (const el of [document.documentElement, ...document.querySelectorAll("[data-page-scroll], [role=tabpanel], [data-dialog-body], [data-detail] *")]) {
    const x = getComputedStyle(el).overflowX;
    if (el.scrollWidth > el.clientWidth + 1 && (el === document.documentElement || x === "auto" || x === "scroll" || el.hasAttribute("data-page-scroll"))) out.push(`se desplaza de lado: ${name(el)}`);
  }

  // Nada se sale por los lados de la ventana ni de lo que lo contiene y recorta.
  for (const el of scope.querySelectorAll("button, input, h1, h2, h3, p, pre, code, [role=combobox]")) {
    if (!visible(el) || el.closest(".sr-only, [aria-hidden=true], [role=region][tabindex='0'] table")) continue;
    const r = el.getBoundingClientRect();
    const s = getComputedStyle(el);
    if (s.position === "absolute" && (s.clipPath !== "none" || s.opacity === "0")) continue;
    let right = innerWidth;
    for (let p = el.parentElement; p; p = p.parentElement) {
      const ps = getComputedStyle(p);
      if (ps.overflowX !== "visible" && ps.display !== "inline" && ps.textOverflow !== "ellipsis") right = Math.min(right, p.getBoundingClientRect().right);
    }
    if (r.right > right + 1.5 || r.left < -1.5) out.push(`se corta de lado: ${name(el)}`);
  }

  // Los botones enteros y las filas de alto fijo sin que su contenido se salga.
  for (const el of scope.querySelectorAll("button, li[aria-posinset], [data-flow-stack]")) {
    if (!visible(el) || el.closest(".sr-only") || el.querySelector(".truncate, .sr-only")?.closest("button") === el) continue;
    if (el.scrollWidth > el.clientWidth + 2 && getComputedStyle(el).textOverflow !== "ellipsis" && !el.closest("[role=switch], [role=checkbox], [role=radio]")) out.push(`no cabe: ${name(el)}`);
  }

  // Sin doble barra: si la pantalla se desplaza, dentro no hay otra zona grande que también lo haga.
  const scrolls = (el) => ["auto", "scroll"].includes(getComputedStyle(el).overflowY) && el.scrollHeight > el.clientHeight + 1;
  const main = document.querySelector("main");
  for (const outer of document.querySelectorAll("[data-page-scroll], [role=tabpanel]")) {
    if (!scrolls(outer)) continue;
    const inner = [...outer.querySelectorAll("*")].find((el) => visible(el) && scrolls(el) && el.clientHeight > main.clientHeight * 0.55 && !el.closest("[data-detail]"));
    if (inner) out.push(`doble barra de desplazamiento: ${name(inner)}`);
  }

  // En una ventana grande se usa el ancho: de borde a borde de lo que pinta la pantalla, sin contar su cabecera ni los botones.
  if (innerWidth >= 1920 && !dialog) {
    const boxes = [...document.querySelectorAll("[data-page] *")].filter((el) => {
      if (!visible(el) || el.closest("header, [role=tablist], button, input")) return false;
      const s = getComputedStyle(el);
      return parseFloat(s.borderTopWidth) > 0 || s.backgroundColor !== "rgba(0, 0, 0, 0)" || s.borderLeftWidth !== "0px";
    }).map((el) => el.getBoundingClientRect()).filter((r) => r.height > 48);
    const used = boxes.length ? (Math.max(...boxes.map((r) => r.right)) - Math.min(...boxes.map((r) => r.left))) / main.clientWidth : 0;
    if (used < 0.85) out.push(`solo usa el ${Math.round(used * 100)} % del ancho`);
  }
  return [...new Set(out)].slice(0, 5);
}
