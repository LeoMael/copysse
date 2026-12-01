/** Lo primero que se lee: el navegador se abre AQUÍ, una vez; el otro equipo no lo necesitará. */
export function BrowserNote() {
  return (
    <section className="flex flex-col gap-1 text-[0.8125rem]" aria-label="Dónde se abre el navegador">
      <p>
        Se abre el navegador <strong>en este equipo</strong>, una sola vez, para autorizar la llave (si ya tienes claude.ai
        abierto, es un clic en «Autorizar»). En el otro equipo no hará falta navegador: solo importarás el archivo.
      </p>
      <p className="text-muted-foreground">
        Si tu navegador ya tiene claude.ai abierto, solo verás la página «Autorizar»: un clic, sin email ni códigos por correo.
        Si te pide iniciar sesión, es porque el navegador no tiene la sesión de claude.ai abierta.
      </p>
    </section>
  );
}
