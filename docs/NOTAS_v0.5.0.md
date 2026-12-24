# copysse 0.5.0

**Conectar con tu servidor como con cualquier programa de ssh**, guardar cada cosa donde quieras (**workspaces**) y **seguir en el servidor lo que ya habías guardado allí**. Cómo se usa: [GUIA_SERVIDOR.md](GUIA_SERVIDOR.md). Diseño y detalle: [DISENO_v0.5.0.md](DISENO_v0.5.0.md), [API_v0.5.0.md](API_v0.5.0.md).

**Nada está firmado.** Windows dirá «editor desconocido» y, en macOS, la primera vez hay que abrir con clic derecho → Abrir. Las versiones de Windows y macOS no se han probado en equipos reales. Comprueba `SHA256SUMS`.

## Lo nuevo

- **Conectar:** usuario y servidor, o un alias de tu `~/.ssh/config`, y listo; no hace falta preparar nada ni inventar una frase. Entra con tu llave o con **contraseña**, que nunca se guarda ni aparece en ninguna orden. **«No volver a pedir la contraseña»** añade una llave de este equipo, como `ssh-copy-id`. Si el servidor es nuevo, copysse te enseña su huella y tú la aceptas; una que haya cambiado no se acepta nunca.
- **El último servidor que usaste** es el que se usa, sin elegir uno por defecto. Se puede desconectar (se queda en la lista) y olvidar (sin tocar el servidor).
- **Resumen:** al entrar en Servidor, de un vistazo, tus workspaces, lo suelto, las cuentas, lo que hay abierto allí y si falta algo.
- **Workspaces:** los que quieras («trabajo», «personal», «notas»…), cada uno **con frase** (el servidor solo guarda datos cifrados) o **sin cifrar** (sin frase, pero lo lee quien administre el servidor; se avisa).
- **Lo suelto:** subir una conversación, una skill o una cuenta sin meterla en ningún workspace, con su propia frase.
- **Usar en el servidor:** una conversación guardada allí se sigue allí con un botón, con su proyecto o sin él, aunque apagues tu equipo. Al traerla, la versión nueva queda también en su workspace.
- **Otro equipo sin repetir la frase:** «Dar acceso a otro equipo…» da un código que dura 10 minutos y vale una vez.
- **Código de recuperación:** en vez de inventar una frase, copysse genera un código largo y lo guarda en un archivo. Guárdalo fuera del equipo: sin él, y sin otro equipo que ya tenga abierto el workspace, no se recupera.

En la CLI: `server use|disconnect|forget|install-key|keys|ssh-hosts|summary|run`, `space ls|new|open|pair|rm`, `loose ls|rm`, `--space` y `--loose` en `push` (y en `ext push`), `--space` en `pull`.

## Si ya usabas un servidor

No hay que hacer nada: lo que tenías está en el workspace **«personal»**, con la misma frase, y un copysse 0.3.1 o 0.4 en otro equipo lo sigue usando. Los workspaces nuevos y lo suelto solo los ven los equipos con la 0.5.0. No hay que instalar nada en el servidor para guardar cosas; para «Usar en el servidor» hace falta allí copysse, tmux y la herramienta, como para pasar el trabajo.

## Cambios que afectan a scripts

- **`server add` ya no pide una frase ni crea `personal`**, y termina con 0. Con `--passphrase-stdin` sigue haciéndolo, como antes.
- **Sin `--server`** se usa el último usado, salvo que haya uno fijado (`server use NOMBRE --default`). El que ya tenías por defecto cuenta como fijado: nada cambia hasta que lo quites con `--no-default`.
- Un servidor nuevo con `--json` da el código 5 `host_key_unknown` con la huella en `data`; se repite con `--host-key SHA256:…`.
- `copysse version --json`: `{version, features}`, para saber qué admite antes de usarlo (`handoff`, `server_run`, `workspaces`, `askpass`, `loose`).
- Errores nuevos: `needs_password`, `wrong_password`, `host_key_unknown`, `space_downgrade`, `pair_gone`. Confirmaciones de peligro nuevas: `plain_space`, `space_rm`, `loose_plain`, `loose_rm`.

## Límites conocidos

- Contraseña: hace falta OpenSSH 8.4 o posterior en tu equipo. El de serie de Windows 10 puede ser anterior: ahí, con llave.
- En Windows no hay conexión compartida: sin una llave instalada, cada operación pide la contraseña.
- No se contesta a un segundo factor ni a una contraseña caducada: entra antes con `ssh`.
