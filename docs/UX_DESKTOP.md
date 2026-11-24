# UX de la app de escritorio

Normativo para `desktop/frontend`. Describe la app tal como es: una revisión que lo contradiga se rechaza o actualiza este documento en el mismo cambio. Última revisión: 2026-11-24.

Origen: en la primera versión el usuario no encontraba cómo llevar su cuenta de Claude Code a otro equipo, "Sesiones" se entendía como inicio de sesión (eran chats) y la pantalla de Estado era ruidosa. Después la vio "poco profesional, con demasiados pasos y lenta". De ahí salen los principios.

## Principios

1. **Organizar por tareas, no por piezas técnicas.** Inicio pregunta "¿Qué quieres hacer?".
2. **Palabras del usuario.**
   - "Conversaciones", no "sesiones".
   - "Tu cuenta", no "auth".
   - "Llave de acceso", explicando qué es la primera vez que aparece.
   - "Diagnóstico", no "doctor".
   - Nunca se usan IDs, `CLAUDE_CONFIG_DIR` ni rutas internas como texto principal. Pueden aparecer en un "Detalles" plegado.
3. **Una pantalla por tarea y un solo botón.** Valores por defecto ya elegidos, la opción recomendada marcada y nunca se pierde lo que ya se escribió. Las preguntas del backend (`op:confirm`, `op:choose`) solo salen cuando hacen falta.
4. **Decir qué va a pasar antes y qué hacer después.**
   - Antes de confirmar, un resumen en lenguaje llano.
   - Al terminar, una pantalla de éxito con el siguiente paso concreto, por ejemplo: "En el otro equipo abre copysse → Traer mi cuenta".
5. **El camino recomendado no pide navegador ni iniciar sesión en el equipo de destino.** Con "Copiar mi sesión" tampoco en el de origen. Lo que requiere navegador (la llave, iniciar sesión allí) es opcional, va en "Opciones avanzadas" y lo dice en su texto.
6. **Pistas de la ventana, no de la terminal.** Los errores y los pasos siguientes nombran pantallas y botones ("Ve a Diagnóstico → Olvidar llave no válida"), nunca comandos de copysse. Si iniciar sesión falla, el diálogo ofrece además la terminal como alternativa.
7. **La seguridad se mantiene intacta** (DESKTOP_BRIDGE.md):
   - confirmación de peligro;
   - secretos solo en campos de contraseña no controlados;
   - texto nunca como HTML;
   - nada de la cuenta ni ningún secreto en `localStorage`. La única excepción son las preferencias de la interfaz con valores de una lista cerrada, como la vista de Mis cuentas (`useStoredChoice`).

## Estructura de la ventana

- **Barra lateral**, en tres grupos:
  - arriba: Inicio e Importar archivo;
  - "Entre equipos": Llevar mi cuenta, Traer mi cuenta, Llevar conversaciones y Traer conversaciones;
  - "Este equipo": Mis cuentas, Diagnóstico y Preparar este equipo.
- **Barra superior:** dónde estás (icono y nombre de la pantalla) y, a la derecha, el botón de Diagnóstico con su estado ("Todo bien" / "3 avisos"), que lleva a Diagnóstico. **No hay selector global de herramienta.**
- **La herramienta sale de la cuenta.** Cada pantalla que necesita una cuenta tiene un `AccountPicker`:
  - un desplegable con las cuentas de todas las herramientas detectadas que pueden hacer esa tarea, agrupadas por herramienta (cabecera con su icono y nombre);
  - elegir una cuenta elige también su herramienta (`{tool, account}`);
  - con una sola herramienta no hay grupos;
  - con una sola cuenta, se muestra sin desplegable;
  - por defecto, la cuenta con la que se llegó (p. ej., desde Mis cuentas) o la principal de la primera herramienta.
- **Identidad de cada herramienta:** un monograma de dos letras sobre su color (`ToolIcon`; tonos en `src/styles/tools.css`, claro y oscuro). Sin logotipos ni marcas registradas.

  | Herramienta | Nombre visible | Monograma |
  |---|---|---|
  | `claude` | Claude Code | CC |
  | `codex` | Codex | CX |
  | `agy` | Antigravity | AG |
  | `opencode` | OpenCode | OC |

  Las desconocidas usan las iniciales del nombre del backend y los tonos neutros. Las experimentales llevan la insignia "experimental" junto al nombre (`ToolLabel`). El avatar de cada cuenta es su inicial sobre el color de su herramienta.

## Anchos y barra de acciones

- **`Page` tiene dos anchos**, con el mismo contenedor en todas las pantallas: máximo 1200 px, centrado en ventanas muy anchas.
  - `full`: listas y paneles a todo el ancho (Inicio, Mis cuentas, Diagnóstico).
  - `form`: formularios y asistentes en una columna legible de unos 768 px (el resto de pantallas).
- **Panel lateral.** Con ≥ 960 px de contenido, una pantalla `form` que declara un panel (`PageAside`, en la práctica `WizardAside`) lo muestra a la derecha de la columna, fijo al desplazarse (sticky).
  - El panel tiene "Resumen" (lo elegido hasta ahora: la cuenta con su icono, el método, el destino, cuántas conversaciones y cuánto ocupan) y "Qué pasará después" (o "En el otro equipo"), con los mismos pasos que dirá la pantalla de éxito.
  - Lo tienen Llevar mi cuenta, Llevar conversaciones, Traer mi cuenta, Traer conversaciones e Importar archivo.
  - Repite lo que dice el formulario, nunca añade nada imprescindible: en una ventana estrecha desaparece sin que falte nada.
  - **Sin panel** (Preparar este equipo, pantallas de éxito) **o sin sitio, la columna se centra**: no queda un hueco vacío a la derecha.
- **`ActionBar`:** en los formularios largos, el botón principal va en una barra pegada abajo, siempre visible, con a la izquierda qué falta o qué va a pasar ("Falta la frase de paso.", "Antes lo confirmas."). El botón dice lo que hace: "Crear archivo cifrado", "Crear archivo con 2 conversaciones", "Instalar mi cuenta", "Traer 2 conversaciones".
- **Desplazamiento.** Se desplaza `<main>`, no la ventana. `Page` es `relative`: los inputs ocultos de Radix (radio, select) se posicionan dentro de la pantalla y no desplazan la ventana. Ninguna sección lo repite.

## Inicio: "¿Qué quieres hacer?"

1. **Entre equipos:** cuatro tareas en dos columnas, cada una con icono, título y una línea. Si ninguna herramienta detectada lo permite, la tarea sale desactivada y lo dice.

   | Tarea | Lleva a |
   |---|---|
   | **Llevar mi cuenta a otro equipo**: "Para usar Claude Code o Codex en otro PC" | Llevar mi cuenta |
   | **Llevar conversaciones a otro equipo**: "Para continuar un chat en otro PC" | Llevar conversaciones |
   | **Traer mi cuenta a este equipo**: "Tienes un archivo de cuenta de otro equipo" | Traer mi cuenta |
   | **Traer conversaciones a este equipo**: "Tienes un archivo de conversaciones" | Traer conversaciones |

2. **Zona compacta para soltar un archivo:** "Suelta aquí cualquier archivo de copysse", con "Elegir archivo…". `DetectFile` dice qué contiene y se abre la pantalla adecuada con el archivo ya elegido. Si no es de copysse, se dice en lenguaje llano, con qué hacer.
3. **Tus cuentas:** las cuentas en sí, no solo el recuento.
   - Una tarjeta por herramienta (icono, nombre y cuántas tiene), en columnas que llenan el ancho.
   - En cada tarjeta, las 3 primeras cuentas de forma compacta: avatar, correo (o comando), comando y el punto de color de su estado. El texto del estado va al pasar el ratón y para el lector de pantalla.
   - Si hay más, "y N más de <herramienta>".
   - En la cabecera de la sección, cuántas piden algo ("2 cuentas sin sesión") y "Ver todas (N)".
   - Pulsar una cuenta (o "y N más") abre Mis cuentas filtrada por su herramienta.
   - Sin herramientas con cuentas lo dice; sin cuentas, ofrece ir a Mis cuentas.
4. **Este equipo:** Diagnóstico y Preparar este equipo, cada uno con su resumen y su estado a la derecha ("3 avisos", "Falta 1 paso", "Listo"). Van en dos columnas si hay sitio.

## Apartados numerados (`FlowSection`)

Llevar mi cuenta, Traer mi cuenta, Traer conversaciones e Importar archivo son **una sola pantalla con apartados numerados**:

- Cada apartado lleva su número (o ✓ si está hecho), su título y una línea de qué se decide.
- Si ya tiene un valor por defecto, sale **plegado con su resumen** y "Cambiar"; abierto, "Hecho".
- Lo que aún no toca sale **en gris** con solo su título: dice qué falta sin pedir nada.
- Un apartado con algo que hacer ahora tiene el borde de acento.

## Llevar mi cuenta

Apartados:

1. **Cuenta:** `AccountPicker` con las cuentas de las herramientas que permiten llevar la cuenta (`caps.auth`).
2. **Cómo llevarla:** plegado con su resumen.
   - **"Copiar mi sesión"** es el recomendado y ya está elegido. Lleva el aviso breve, no alarmista: "Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Mis cuentas y la vuelves a copiar."
   - En "Opciones avanzadas (requieren navegador)": **"Llave de acceso"**, que se autoriza una vez en el navegador de este equipo, e **"Iniciar sesión en el otro equipo"**.
3. **Según el método:**
   - con la llave y sin una guardada, **"Crear la llave"**: el método automático ("Esperando al navegador…", con el enlace y "Abrir enlace", y el código si se pide) y, si falla, el manual (copiar el comando y pegar la llave; los trozos que la terminal partió se unen solos);
   - con "Iniciar sesión en el otro equipo", **"En el otro equipo"**: los pasos allí y el botón "Entendido".
4. **Destino:**
   - **"Archivo cifrado y frase de paso":** la ruta por defecto (`PathField`: nombre destacado, carpeta debajo y "Cambiar…") y la frase de paso dos veces, con medidor de longitud (mínimo 12) y aviso de si coinciden;
   - o **"Envío directo por SSH"** (`usuario@equipo`), con "Enviar directo por SSH, sin archivo".

Panel lateral: cuenta, cómo, archivo o equipo de destino, y "En el otro equipo".

Al terminar, la pantalla de éxito:
- dónde quedó el archivo, con "Copiar ruta";
- los pasos en el otro equipo: "Abre copysse → Traer mi cuenta → elige el archivo → escribe la frase";
- recordar borrar el archivo del USB o del correo.

`authModes` de Claude es `["creds", "token"]` en todos los sistemas.

## Traer mi cuenta, Traer conversaciones e Importar archivo

Las tres empiezan igual (`ImportFlow`, apartado común `FileSection`):

1. **"El archivo":** zona para soltar o "Elegir archivo…". Una vez elegido, la tarjeta del archivo (`FileCard`) muestra:
   - nombre y carpeta;
   - qué contiene, según `DetectFile`, que mira **el contenido, no la extensión**: "Comprobando…", "Cuenta cifrada", "Conversaciones", "No es de copysse";
   - "Elegir otro…".
2. **Lo siguiente depende del tipo del archivo, no de la pantalla.**
   - Si "Traer mi cuenta" recibe un paquete de conversaciones, o al revés, lo dice y ofrece abrir la pantalla correcta.
   - "Importar archivo" acepta cualquiera.
   - Mientras no hay archivo, los apartados que vendrán salen en gris.

**Traer mi cuenta** (`.copysse-auth`):

2. **"Ábrelo con su frase de paso":** campo de contraseña. "No necesitas navegador ni iniciar sesión: solo esta frase."
3. **"En qué cuenta se instala":** plegado en **"Según el archivo"** (recomendado: la cuenta que dice el archivo o, si aquí no existe, la principal). La alternativa es "Elegir la cuenta" (`AccountPicker`). Desde Mis cuentas llega ya con "Elegir la cuenta" y esa cuenta.

Botón: "Instalar mi cuenta". Si la cuenta de destino ya tiene sesión, el backend pregunta con una **elección** (`op:choose`), no con un sí/no:
- "Reemplazar `claudeN` (email)", una opción por cada cuenta de la herramienta;
- "Agregar como cuenta nueva (`claudeN+1`)";
- "Cancelar".

La recomendada es la cuenta indicada explícitamente; si no, la del mismo email; si no, "nueva".

Al reemplazar, con honestidad:
- se pregunta si olvidar una llave guardada que taparía las credenciales;
- en Windows, se avisa si el `claude` normal no usará la llave;
- se avisa si hay sesiones abiertas en esa cuenta.

La pantalla de éxito dice con quién quedó iniciada la herramienta y cómo abrirla ("Abre una terminal nueva y escribe `claude2`"). Ofrece "Ver estado" y, si falta, preparar el equipo para que el comando funcione en cualquier terminal (`SetupNotice`).

**Traer conversaciones** (`.copysse`):

2. **"Revisa el contenido"** (`InspectBundle`): de qué equipo viene y cuándo, cuántas conversaciones y de qué herramienta, cuánto ocupan, qué más trae, que está íntegro y los primeros títulos.
3. **"Dónde está el proyecto en este equipo":** "En la misma carpeta que en el otro equipo" o "En otra carpeta", con elegir carpeta; copysse adapta las rutas.
4. **"Qué más traer":** memoria del proyecto y puntos de restauración (ya marcados si vienen), "Traerlas a otra cuenta" y, plegadas en "Opciones avanzadas", "Reemplazar si ya existe", "No corregir las rutas" y "Solo simular".

Botón: "Traer N conversaciones" o "Simular". La pantalla de éxito da el comando para continuar cada chat, con su botón "Copiar", y cómo usarlo ("Pégalo en una terminal y pulsa Intro").

Panel lateral de las tres: el archivo, qué contiene (las conversaciones con su herramienta y tamaño, o "Cuenta cifrada"), en qué cuenta se instala y "Qué pasará después".

## Llevar conversaciones

Es la única tarea con **asistente de dos pasos**, porque elegir de una lista larga y decidir qué incluir son dos cosas distintas.

- Arriba, el indicador "Paso 1 de 2 · ① Elige las conversaciones — ② Qué incluir y dónde guardar".
- Al cambiar de paso, el foco va al título del paso.
- Atrás y Siguiente conservan todo lo marcado y lo escrito.

1. **Elige las conversaciones:**
   - cuenta (`AccountPicker`), proyecto y búsqueda por título o carpeta;
   - la lista con título legible, fecha relativa ("hace 2 horas"), tamaño e insignia "abierta ahora";
   - cabecera **"Marcar todas (N)"**, que marca o desmarca las que se ven sin tocar las ocultas por la búsqueda. La casilla sale **a medias** (guion) si solo están marcadas algunas de las que se ven;
   - con 200 o más conversaciones, solo se pintan las visibles;
   - esqueleto mientras carga, y un vacío con explicación y "Ver todas" si la búsqueda no encuentra nada.
2. **Qué incluir y dónde guardar:**
   - "Lo que vas a llevar": cuántas, cuánto ocupan, de qué cuenta y los primeros títulos, con "Cambiar";
   - "Qué más incluir": memoria del proyecto y checkpoints, cada uno explicado en una línea;
   - "Dónde se guarda" (`PathField`).

La barra de acciones dice "N conversaciones marcadas · 3.3 MB" y el botón "Crear archivo con N conversaciones". Panel lateral: cuenta, conversaciones y tamaño, archivo y "En el otro equipo".

## Diálogos de operación

`OpDialog` muestra cada operación larga:
- "Lo que va a pasar" (`op:review`);
- la pregunta;
- el progreso ("Trabajando…", con Cancelar);
- el resultado ("Terminado", "Cancelado" o "No se completó"), con su explicación si falló.

Reglas:

- **Cuerpo desplazable y pie fijo.** Las acciones (`DialogFooter`) van siempre abajo, a la vista, aunque el plan o la lista de opciones sean largos o la ventana baja. Se declaran junto a su pregunta, pero se pintan en el pie.
- **Confirmación** (`op:confirm`): el foco empieza en "No". Con `danger`, el "sí" es un botón rojo ("Sí, continuar") que solo se activa tras marcar "Entiendo el riesgo".
- **Elección** (`op:choose`): opciones grandes de tipo radio, con la recomendada preseleccionada, con el foco e insignia "Recomendado". Solo "Continuar" elige. Los ids se devuelven tal cual.
- **Enter y Escape nunca confirman ni eligen.** Escape responde "No", cancela o cierra lo terminado.
- **Dato pedido** (`op:input`): campo no controlado que se vacía al enviar.
- **Enlaces** (`op:open_url`): copysse nunca abre el navegador solo, porque la herramienta ya lo abre y saldrían dos pestañas. Se muestra el enlace con "Abrir enlace".
- Cuando la pantalla enseña el éxito (o el error junto al campo), el diálogo se cierra solo.

## Pantallas de éxito (`SuccessPanel`)

- Título con ✓ ("Archivo cifrado listo"), una línea de qué se hizo y lo concreto: el archivo con "Copiar ruta", los comandos para continuar, la cuenta…
- **`NextSteps`:** los pasos siguientes numerados, con nombres de pantallas y botones en negrita ("En el otro equipo", "Para continuar").
- Las líneas del backend van plegadas en "Detalles".
- Las acciones ("Volver al inicio"…) van al pie.
- Al aparecer, el foco va al título.
- "Preparar este equipo" sin nada pendiente usa el mismo panel ("Este equipo ya está listo").

## Mis cuentas

- **Todas las herramientas con cuentas a la vez**, una sección por herramienta: icono, nombre, "experimental" si lo es, cuántas cuentas tiene y "Añadir". Antigravity explica que cada cuenta adicional tiene su propio inicio de sesión de Google y que la principal es la sesión habitual de Antigravity.
- **Encima de las secciones:**
  - el filtro rápido "Todas · Claude Code · Codex · Antigravity", con iconos y recuentos;
  - a la derecha, el conmutador **"Lista / Tarjetas"**, con iconos y `aria-pressed`. La elección se recuerda en este equipo (`localStorage`, siempre dentro de try/catch; si falla o guarda algo que no vale, "Lista").
- **Vista "Lista":** una **fila** por cuenta (no tarjetas sueltas, no tabla). En un contenedor ancho, el estado va en su propia columna, alineado entre filas.
- **Vista "Tarjetas":** una cuadrícula de tarjetas de altura uniforme, con la misma información, la misma regla de acciones y la acción visible siempre abajo.
- **Las dos vistas comparten toda la lógica** (`useAccountItem`, `accountView`, `PrimaryAction`, `AccountMenu`, "¿Qué hago?"); solo cambia el layout.
- **Lo que se ve de cada cuenta:**
  - avatar;
  - correo (o comando);
  - insignia **"Principal"** o **"Por defecto"** (como mucho una: la principal ya es la de por defecto mientras no se elija otra);
  - comando (`claude-trabajo`), conversaciones y, si el correo no lo dio la llave, "vía llave de acceso";
  - estado con punto de color: "Sesión iniciada", "Sin iniciar", "Llave guardada (sin comprobar)" o "Sesión cerrada en este equipo".
- **Una acción visible, siempre secundaria, y el resto en el menú "…".** La visible es la más útil según el estado, en este orden:
  1. "Volver a copiar mi sesión" (sesión cerrada);
  2. "Iniciar sesión", si la herramienta sabe hacerlo sola (`caps.login`), o, si no, "Traer mi cuenta";
  3. "Comprobar" (llave sin comprobar, con `caps.liveCheck`);
  4. "Usar por defecto";
  5. "Llevar a otro equipo".

  El menú tiene lo demás ("Comprobar con el servicio", "Traer de un archivo", "Iniciar sesión de nuevo"…), "Detalles" y, salvo en la principal, "Quitar…".
- **"¿Qué hago?"** junto al estado, cuando el estado pide hacer algo. Despliega una línea concreta; por ejemplo, para la sesión cerrada: "En el otro equipo: Llevar mi cuenta → Copiar mi sesión. Aquí: Traer mi cuenta y elige ese archivo."
- **Comprobar con el servicio:** antes, un diálogo explica que el estado solo dice lo que guarda este equipo y que la comprobación gasta un poco de la cuota. El resultado sale en "Comprobar con el servicio". Nunca se dice "Verificado".
- **"Quitar…":** un diálogo con "Cerrar también la sesión en el servicio (logout)". Después, la confirmación de peligro del backend, con lo que se borra.
- **"Añadir cuentas":** un panel en línea.
  - Herramienta, si hay varias.
  - Cuántas, con "Una más" (1 por omisión).
  - Vista previa de los nombres (`claude2`, `claude3`…, el siguiente número libre).
  - "Ponerle un nombre propio", plegado.
  - Una sola confirmación. Después, "Iniciar sesión" en cada cuenta nueva.
  - Si al equipo le falta prepararse, lo avisa con "Preparar ahora".
- **Numeración:** la principal se abre con `claude`. Las que se crean sin nombre propio son `claude2`, `claude3`… (carpetas `~/.claude-2`…), y lo mismo con `codex2`, etc.
- **Comandos en cualquier terminal:** cada cuenta extra tiene un lanzador (`claude2.exe` en `%USERPROFILE%\.local\bin`; `~/.local/bin/claude2` en Linux y macOS), que se crea solo al añadir, importar o quitar cuentas.

## Diagnóstico y Preparar este equipo

Son las dos pantallas de "Este equipo": van juntas en la barra lateral y en Inicio, y Diagnóstico enlaza a Preparar.

**Diagnóstico:**
- Arriba, un resumen: "Todo bien." o "3 avisos que revisar.", con una línea de cuántos se arreglan con un clic. "Volver a comprobar" y "Preparar este equipo" van en la cabecera.
- **"Requiere atención":** avisos y errores agrupados por herramienta, cada uno con:
  - título;
  - qué significa y si importa;
  - dónde está;
  - botón de arreglo cuando hay una solución segura (`StartFix`; el texto lo da `fixLabel`).
- **"Opcional":** lo que no hace falta para usar la app (p. ej., "Instalar comando de terminal").
- **Lo correcto, plegado** por herramienta ("✓ 8 comprobaciones correctas").
- **Iconos y color, no palabras repetidas.** Nada de "Correcto:" o "Aviso:" encima de cada línea. El nivel va en `aria-label`. Los iconos de nivel son los mismos en las líneas, los avisos y los toasts (`LevelIcon`).

**Preparar este equipo:**
- Todo lo que hace falta, a la vista y ya marcado, en tres grupos: "Hace falta", "Opcional" y "No se puede hacer desde aquí" (bloqueado, con "Por qué no se puede").
- "Preparar" con una sola confirmación, y "Ahora no". La barra dice si algo necesita permisos de administrador.
- La primera vez se abre sola, si algo hace falta.
- **Equipo ya listo:** "Este equipo ya está listo", lo que ya está en su sitio y solo "Ir a Inicio". No se abre sola, Inicio dice "Listo" y los avisos de las demás pantallas (`SetupNotice`) no salen.

## Estilo

- **Sistema de diseño:** Tailwind v4 y primitivas de Radix al estilo shadcn/ui, con Inter incluida en la app y tokens en `src/styles/globals.css`.
- Letra base de 14 px, un color de acento y tema claro y oscuro según el sistema (`prefers-color-scheme`).
- **Estados:**
  - vacíos con explicación y acción;
  - carga con esqueletos (nunca bloquea);
  - errores en lenguaje llano con "Qué hacer".
- **Rendimiento:**
  - caché de lecturas que muestra lo guardado y refresca en segundo plano, y que se invalida tras cada operación;
  - listas largas virtualizadas.
- **Accesibilidad:**
  - cada región tiene nombre;
  - los botones de cada cuenta llevan la cuenta en su nombre accesible;
  - todo se puede hacer con teclado o con el ratón.
- **Capturas de referencia:** `npm run screenshots`, en claro y en oscuro, a 1280×800. Hay dos opciones:
  - `--size 960x640` o `--size 1440x920` para otros tamaños;
  - `--only <nombre>` para una sola.

  Algunas: `01-home` y `31-home-full` (Inicio con tus cuentas), `09-accounts` y `32-accounts-cards` (las dos vistas), `33-send-chats-aside` (panel lateral a 1440), `14-dialog-danger`, `15-dialog-choose` y `30-dialog-plan` (diálogos), y `19-accounts-session-closed`.

## Reglas de backend que la app da por hechas

- **"Copiar mi sesión" es el modo de llevar una cuenta** (credenciales, `authMode` creds) y se llama así en todas partes: la app, `present`, los adaptadores, la ayuda de la CLI y estos documentos. `auth export` y `auth send` usan `--mode creds` por defecto; la llave solo con `--mode token`.
- **Sesión cerrada en este equipo:** si una cuenta en modo creds deja de tener sesión, `Account.sessionClosed` es `true`. Diagnóstico da un aviso por cuenta (`account.session`) con la misma pista y sin botón de arreglo.
- **Nombres de archivo que dicen qué contienen:**
  - conversaciones: `conversaciones-<proyecto>-<AAAAMMDD-HHMM>.copysse`;
  - cuenta: `cuenta-<herramienta>-<cuenta>-<AAAAMMDD-HHMM>.copysse-auth`.
- **La llave nunca se muestra, nunca cruza el puente y nunca se guarda en un log.** El método automático ejecuta `claude setup-token` en una pseudo-terminal (ConPTY en Windows); es EXPERIMENTAL hasta verificarlo con uno real.
- **Nombre de las herramientas en el backend:** `DisplayName()` da el nombre del producto sin el id entre paréntesis ("Claude Code", "Codex", "Antigravity CLI", "OpenCode"). La app muestra el suyo (tabla de arriba); la CLI y la TUI usan el id (`agy`) solo donde es lo que se escribe (`--tool`, tablas, comandos).
