# UX de la app de escritorio (rediseño del 2026-11-14)

Normativo para `desktop/frontend`. Motivo: en la primera versión el usuario no encontraba cómo llevar su cuenta de Claude Code a otro equipo. "Sesiones" se entendía como inicio de sesión y eran chats, y la pantalla de Estado era ruidosa.

## Principios

1. **Organizar por tareas, no por piezas técnicas.** La pantalla de inicio pregunta "¿Qué quieres hacer?".
2. **Palabras del usuario.**
   - "Conversaciones", no "sesiones".
   - "Tu cuenta", no "auth".
   - "Llave de acceso (token)", explicando qué es la primera vez que aparece.
   - "Diagnóstico", no "doctor".
   - Nunca se usan IDs, `CLAUDE_CONFIG_DIR` ni rutas internas como texto principal. Pueden aparecer en un "Detalles" plegado.
3. **Una decisión por paso.** Los asistentes tienen pasos numerados y visibles ("Paso 2 de 4"), valores por defecto ya elegidos y la opción recomendada marcada. Hay Atrás y Siguiente, y nunca se pierde lo que ya se escribió.
4. **Decir qué va a pasar antes y qué hacer después.**
   - Antes de confirmar, un resumen en lenguaje llano.
   - Al terminar, una pantalla de éxito con el siguiente paso concreto, por ejemplo: "En el otro equipo abre copysse → Traer mi cuenta".
5. **La seguridad se mantiene intacta** (DESKTOP_BRIDGE.md): confirmación de peligro, secretos solo en campos de contraseña, texto nunca como HTML.

## Pantalla de inicio: "¿Qué quieres hacer?"

Tarjetas grandes, cada una con icono, título y una línea de explicación:

| Tarjeta | Lleva a |
|---|---|
| **Llevar mi cuenta a otro equipo**: "Para usar Claude Code / Codex en otro PC sin volver a iniciar sesión" | Asistente A |
| **Traer mi cuenta a este equipo**: "Tienes un archivo .copysse-auth de otro equipo" | Asistente B |
| **Llevar conversaciones a otro equipo**: "Para continuar un chat en otro PC" | Asistente C |
| **Traer conversaciones a este equipo**: "Tienes un archivo .copysse" | Asistente D |
| **Mis cuentas**: "Varias cuentas de Claude o Codex en este equipo" | Pantalla Cuentas |
| **Diagnóstico**: resumen en una línea ("Todo bien" / "2 avisos") | Pantalla Diagnóstico |

Arriba: selector de herramienta (Claude Code por defecto), con su nombre e insignia "experimental". La barra lateral se mantiene para navegar, con los mismos nombres que las tarjetas.

## Asistente A: Llevar mi cuenta a otro equipo

1. **Qué cuenta.** Herramienta y cuenta, con la principal preseleccionada; se muestran email y estado.
2. **Cómo.**
   - Claude: "Llave de acceso (recomendado)", que dura 1 año y es oficial, o "Copiar mi sesión actual", que es rápida, no oficial y puede desconectar el otro equipo; esta última va con aviso amarillo.
   - Codex: explicar que se *mueve* el inicio de sesión: hay que cerrarlo aquí o volver a iniciarlo en el otro equipo.
3. **Crear la llave.** Solo si es token y la cuenta aún no tiene uno guardado.
   - Se muestra el comando que hay que ejecutar (`claude setup-token`) con un botón "Copiar", y las instrucciones: "Ábrelo en una terminal, aprueba en el navegador y pega aquí la llave".
   - Hay un campo de contraseña "Pega la llave" y un botón "Guardar llave" (`StartTokenInstall`).
   - Si ya hay una llave guardada, el paso se salta y aparece "✓ Ya tienes una llave guardada".
4. **Cómo llevarla.**
   - "Archivo cifrado (USB, correo…)": ruta por defecto más una frase de paso dos veces, con un medidor de longitud de al menos 12 caracteres.
   - "Directo por SSH": `usuario@equipo` (`StartAuthSend`).
5. **Listo.** Dónde quedó el archivo y los pasos para el otro equipo: "Abre copysse → Traer mi cuenta → elige el archivo → escribe la frase". Se recuerda borrar el archivo del USB.

## Asistente B: Traer mi cuenta a este equipo

1. Soltar o elegir el archivo `.copysse-auth`.
2. Frase de paso y cuenta de destino. Por defecto, la que dice el archivo o la principal.
3. Confirmación con el resumen y después instalación.
4. Pantalla de éxito: "✓ Claude Code ya está iniciado con <email>". Se ofrece borrar el archivo y "Probar ahora" (`AuthStatus`).

## Asistentes C y D: conversaciones

- **C:**
  1. Herramienta, cuenta y proyecto. Por defecto, la carpeta elegida o "todos".
  2. Lista de conversaciones con título legible, fecha relativa ("hace 2 horas"), tamaño y la insignia "abierta ahora". Se puede marcar varias.
  3. Qué incluir: memoria del proyecto y checkpoints, explicados en una línea cada uno.
  4. Dónde guardar.
  5. Listo, con los pasos para el otro equipo.
- **D:**
  1. Soltar el archivo.
  2. Resumen (`InspectBundle`): de qué equipo viene, cuántas conversaciones y su tamaño.
  3. Dónde está el proyecto en este equipo, con elegir carpeta y una explicación de por qué se pregunta.
  4. Opciones avanzadas plegadas.
  5. Confirmar.
  6. Listo, con el comando para continuar el chat, un botón Copiar y la explicación "pégalo en una terminal".

## Mis cuentas

- Tarjetas por cuenta en vez de tabla: nombre, email, herramienta, estado ("Sesión iniciada" / "Sin iniciar"), número de conversaciones e insignia "Se abre con `claude`" si es la activa.
- Acciones visibles:
  - "Usar por defecto";
  - "Llevar a otro equipo", que abre el asistente A con esa cuenta;
  - "Quitar".
- **"Añadir cuenta"** es un asistente de 3 pasos:
  1. nombre y comando, con explicación;
  2. qué copiar, con los valores por defecto marcados;
  3. cómo iniciar sesión en ella.

## Diagnóstico

- **Agrupado por herramienta.**
- **Arriba, los avisos y errores**, cada uno con:
  - título;
  - explicación de qué significa y si importa;
  - botón **"Arreglar"** cuando hay una solución segura (`StartFix`).
- **Las comprobaciones correctas, plegadas:** "✓ 8 comprobaciones correctas" (ver detalle).
- **Iconos y color, no palabras repetidas.** Nada de "Correcto:" o "Aviso:" encima de cada línea. Para lectores de pantalla, el nivel va en `aria-label` o en un texto solo para lectores de pantalla.
- **Avisos que no aplican a la app de escritorio:** por ejemplo, "copysse no está en el PATH" se muestra como información opcional ("Si quieres usar copysse desde la terminal…"), con el botón "Instalar comando de terminal" si el backend lo ofrece.

## Estilo

Tipografía legible (16 px de base), mucho espacio, un color de acento, estados vacíos con explicación y acción, carga con esqueletos, errores en lenguaje llano con "Qué hacer". Tema claro y oscuro según el sistema. Atajos opcionales; todo se puede hacer con el ratón.

## Cambios del 2026-11-14 (segunda prueba del usuario)

**Problemas observados:**
- El usuario exportó conversaciones (`.copysse`) e intentó importarlas en "Traer mi cuenta", que pide un `.copysse-auth`.
- Al importar una cuenta, la existente se reemplazaba sin ofrecer agregarla como otra.

1. **Un único "Importar archivo".**
   - En Inicio hay una zona grande para soltar *cualquier* archivo de copysse, más la entrada "Importar archivo" en la barra lateral.
   - El backend detecta el tipo **por el contenido**, no por la extensión (`DetectFile`): un paquete de conversaciones abre el asistente D y un archivo de cuenta abre el asistente B. Si no es de copysse, se dice en lenguaje llano.
   - "Traer mi cuenta" y "Traer conversaciones" siguen existiendo, pero si les das el archivo del otro tipo te redirigen ("Este archivo contiene conversaciones, no una cuenta → Abrir Traer conversaciones").
2. **Nombres de archivo que dicen qué contienen**, en la CLI y en la app:
   - conversaciones: `conversaciones-<proyecto>-<AAAAMMDD-HHMM>.copysse`;
   - cuenta: `cuenta-<herramienta>-<cuenta>-<AAAAMMDD-HHMM>.copysse-auth`.
3. **Reemplazar o agregar al importar una cuenta.** Si la cuenta de destino ya tiene un inicio de sesión, el backend pregunta con una **elección**, no con un sí/no:
   - **"Agregar como cuenta nueva"**: es la opción recomendada si la cuenta de destino salió del archivo ("Según el archivo") y el email es distinto o no se conoce. Crea la cuenta siguiente de la numeración (ver punto 4), copia la configuración por defecto, instala ahí la cuenta y regenera los comandos.
   - **"Reemplazar la de `claude`"**: es la recomendada si elegiste tú la cuenta ("Elegir la cuenta") o si es el mismo email. Hace respaldo de la anterior.
   - **"Cancelar".**
4. **Numeración de cuentas.**
   - La cuenta principal se abre con `claude`. Las siguientes que se crean sin nombre propio son `claude2`, `claude3`… (nombre de cuenta `2`, `3`…, carpetas `~/.claude-2`, `~/.claude-3`), y lo mismo con `codex2`, etc.
   - En la UI cada cuenta se muestra por su **email** cuando se conoce y, si no, por su comando.
   - El asistente "Añadir cuenta" propone el siguiente número libre (editable).

## Cambios del 2026-11-14 (tercera ronda)

1. **Crear la llave sin terminal** (asistente A, paso "Crear la llave").
   - El backend ejecuta `claude setup-token` en una pseudo-terminal: `go-pty`, con ConPTY en Windows.
   - El usuario solo ve tres cosas:
     - "Esperando al navegador…", con el enlace y el botón "Abrir enlace" si el backend lo detecta (copysse no abre el navegador solo, ver punto 3);
     - un campo para pegar el código del navegador si Claude lo pide;
     - "✓ Llave guardada".
   - **La llave nunca se muestra, nunca cruza el puente y nunca se guarda en un log.** Se instala directamente en el TokenStore. Las líneas de salida que contengan algo con forma de token no se reenvían.
   - Si no se detecta la llave en 10 minutos, si falla la PTY o si el usuario lo prefiere, aparece el método manual actual: copiar el comando y pegar la llave.
   - EXPERIMENTAL hasta verificarlo con un `claude setup-token` real: el formato de la salida no está documentado.
2. **Elegir entre varias cuentas al importar una cuenta.** La elección enumera todas las cuentas de la herramienta:
   - "Reemplazar `claudeN` (email)" por cada una;
   - "Agregar como cuenta nueva (`claudeN+1`)";
   - "Cancelar".

   Recomendada, en este orden: la cuenta indicada explícitamente; si no, la que tenga el mismo email (si se conoce); si no, "nueva".
3. **copysse nunca abre el navegador automáticamente.** Probablemente `claude setup-token` lo abre por su cuenta, y abrirlo también desde copysse daría dos pestañas. La app y la CLI muestran el enlace con "Abrir enlace" y el aviso "Si no se abrió el navegador solo…".

## Cambios del 2026-11-14 (cuarta ronda: usuario de Windows)

**Problema observado:** con los datos traídos de Linux, `claude2` no existía en la terminal y reemplazar el inicio de sesión de una cuenta no tenía efecto visible.

1. **Comandos de las cuentas en cualquier terminal.** Cada cuenta extra tiene un lanzador (`claude2.exe` en `%USERPROFILE%\.local\bin`; `~/.local/bin/claude2` en Linux y macOS) que funciona en CMD, PowerShell, Git Bash y los IDE. Se crea solo al añadir, importar o quitar cuentas.
2. **Diagnóstico** ofrece, cada uno con su botón y confirmación: «Activar comandos claude2…» (crear los lanzadores que falten), «Añadir al PATH» (solo Windows; en Linux/macOS, la línea para el `~/.bashrc`), «Permitir scripts de PowerShell» (directiva Restricted) y «Activar en PowerShell» (la línea en el perfil de las dos ediciones). El perfil ya no sale como correcto si PowerShell no lo ejecuta.
3. **Tras "Añadir cuenta" y tras importar una cuenta**, el resultado dice si su comando ya funciona en una terminal nueva o qué botón de Diagnóstico pulsar.
4. **Reemplazar con honestidad.** Al importar:
   - credenciales en una cuenta que tiene llave guardada: se pregunta si olvidar la llave (recomendado; queda respaldo), que si no taparía las credenciales;
   - una llave en la cuenta principal en Windows: aviso de que el `claude` normal no la usará (solo `claude` desde PowerShell con copysse activado) y se dice qué usa ese `claude` sin la llave; en Windows, "Llevar mi cuenta" recomienda "Copiar mi sesión actual" para la principal;
   - si otra cuenta está activa, la opción no se llama "Reemplazar `claude`" sino "Reemplazar la cuenta principal", con el aviso;
   - si hay sesiones abiertas en esa cuenta, se avisa de cerrarlas.


## Rediseño visual y de flujo (2026-11-14). Sustituye lo anterior donde lo contradiga

**Motivo:** el usuario la vio "poco profesional, con demasiados pasos y lenta", y llevar la sesión copiando las credenciales desconectó el equipo de origen.

- **Una pantalla por tarea y un solo botón.** Los asistentes de varios pasos desaparecen; las preguntas del backend (`op:confirm`/`op:choose`) solo salen cuando hacen falta.
- **"Llevar mi cuenta"** es una sola pantalla: cuenta, "Copiar mi sesión" (credenciales; recomendado y elegido de antemano), destino y frase de paso → "Crear archivo". Ya no se pregunta "¿Vas a seguir usando…?".
  - Aviso breve, no alarmista: "Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Mis cuentas y la vuelves a copiar."
  - "Llave de acceso" e "Iniciar sesión en el otro equipo" van plegadas en "Opciones avanzadas (requieren navegador)", sin "Recomendado". La llave dice primero que el navegador se abre en este equipo, una vez, para autorizar ("autoriza", no "inicia sesión").
  - `authModes` de Claude es `["creds", "token"]` en todos los sistemas.
- **Regla: el camino recomendado no pide navegador ni iniciar sesión en el equipo de destino.** (Con "Copiar mi sesión" tampoco en el de origen.) El destino solo importa el archivo con su frase de paso, y "Traer mi cuenta" lo dice: "No necesitas navegador: solo el archivo y su frase de paso". Lo que requiere navegador (la llave, iniciar sesión allí) es opcional, va en "Opciones avanzadas" y lo dice en su texto.
- **Sistema de diseño:** Tailwind v4 + primitivas de Radix al estilo shadcn/ui, Inter incluida en la app y tokens en `src/styles/globals.css`. Letra base de **14 px**, que reemplaza los 16 px anteriores. Modo oscuro por `prefers-color-scheme`.
- **Rendimiento:**
  - caché de lecturas que muestra lo guardado y refresca en segundo plano, y que se invalida tras cada operación;
  - esqueletos de carga;
  - listas largas virtualizadas.
- **Capturas de referencia:** `npm run screenshots`.
- **Equipo ya listo.** Si nada de "Preparar este equipo" hace falta (ni bloqueado), la pantalla dice "✓ Este equipo ya está listo", lo que ya está en su sitio y un solo botón "Ir a Inicio" (sin lista ni "Preparar"); no se abre sola al arrancar, la tarjeta de Inicio dice "Listo" y los avisos de las demás pantallas no salen.
- **Pistas de la ventana, no de la terminal.** Los errores y los pasos siguientes que muestra la app nombran pantallas y botones ("Ve a Diagnóstico → Olvidar llave no válida, y luego Mis cuentas → Iniciar sesión o Llevar mi cuenta → Llave de acceso"), nunca comandos de copysse. Si iniciar sesión falla, el diálogo ofrece además la terminal como alternativa.
- **Llave partida al copiarla.** Al pegar la llave se unen solos los trozos que la terminal partió (saltos de línea, sangría, relleno, CRLF).

### "Copiar mi sesión" y sesión cerrada (2026-11-14)

- **"Copiar mi sesión" es EL modo de llevar una cuenta** (credenciales, `authMode` creds) y se llama así en todas partes: la app, los textos de `present` y de los adaptadores, la ayuda de la CLI y estos documentos. Nada dice ya "Mover mi sesión". Nota compartida, breve: "Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Mis cuentas y la vuelves a copiar."
- **CLI:** `auth export` y `auth send` usan `--mode creds` por defecto (Claude, Codex y OpenCode); la llave solo con `--mode token`.
- **Sesión cerrada en este equipo.** Si una cuenta en modo creds deja de tener sesión (el otro equipo la renovó o caducó), `Account.sessionClosed` es `true` y su tarjeta en Mis cuentas dice "Sesión cerrada en este equipo", con una línea de qué hacer ("En el otro equipo: Llevar mi cuenta → Copiar mi sesión. Aquí: Traer mi cuenta y elige ese archivo.") y la acción principal "Volver a copiar mi sesión", que abre directamente el selector del archivo y lleva a "Traer mi cuenta" con esa cuenta (y el archivo, si se eligió). `copysse account list` dice "sesión cerrada" en AUTH. Diagnóstico da un aviso por cuenta (`account.session`) con la misma pista y sin botón de arreglo; la preparación del equipo no lo revisa.
- **Mis cuentas igual para todas las herramientas.** "Iniciar sesión" solo sale si la herramienta sabe hacerlo sola (`caps.login`; hoy Claude) y "Comprobar de verdad" solo con `caps.liveCheck`. Sin ellas (Codex), una cuenta sin sesión tiene como acción principal "Traer mi cuenta"; usar por defecto, llevar, traer, detalles y quitar funcionan igual.
- **Captura de referencia:** `19-accounts-session-closed` (Codex, cuenta `codex-trabajo`); `05-send-account-copy` sustituye a `05-send-account-move`.
