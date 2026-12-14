# UX de la app de escritorio

Normativo para `desktop/frontend`. Describe la app tal como es: una revisión que lo contradiga se rechaza o actualiza este documento en el mismo cambio. Última revisión: 2026-12-01 (v0.4.0, menú de 6 y Ajustes, cuentas por su comando, pantalla completa; diseño en [DISENO_v0.4.0.md](DISENO_v0.4.0.md)).

Origen: en la primera versión el usuario no encontraba cómo llevar su cuenta a otro equipo y "Sesiones" se entendía como inicio de sesión. Después vio la app "poco profesional, con demasiados pasos y lenta" y, en la 0.3, con 14 entradas de menú que se repetían. De ahí salen los principios.

## Principios

1. **Organizar por tareas, no por piezas técnicas.** El menú tiene seis entradas y cada pantalla, pestañas o apartados.
2. **Palabras del usuario.**
   - "Conversaciones", no "sesiones".
   - "Tu cuenta", no "auth".
   - "Llave de acceso", explicando qué es la primera vez que aparece.
   - "Diagnóstico", no "doctor".
   - Nunca se usan IDs, `CLAUDE_CONFIG_DIR` ni rutas internas como texto principal. Pueden aparecer en un "Detalles" plegado.
3. **Una pantalla por tarea y un solo botón.** Valores por defecto ya elegidos, la opción recomendada marcada y nunca se pierde lo que ya se escribió. Las preguntas del backend (`op:confirm`, `op:choose`) solo salen cuando hacen falta.
4. **Decir qué va a pasar antes y qué hacer después.**
   - Antes de confirmar, un resumen en lenguaje llano.
   - Al terminar, una pantalla de éxito con el siguiente paso concreto, por ejemplo: "En el otro equipo abre copysse → Traer → De mi servidor".
5. **El camino recomendado no pide navegador ni iniciar sesión en el equipo de destino.** Con "Copiar mi sesión" tampoco en el de origen. Lo que requiere navegador (la llave, iniciar sesión allí) es opcional, va en "Opciones avanzadas" y lo dice en su texto.
6. **Pistas de la ventana, no de la terminal.** Los errores y los pasos siguientes nombran pantallas y botones ("Ve a Este equipo → Olvidar llave no válida"), nunca comandos de copysse. Si iniciar sesión falla, el diálogo ofrece además la terminal como alternativa.
7. **La seguridad se mantiene intacta** (DESKTOP_BRIDGE.md):
   - confirmación de peligro;
   - secretos solo en campos de contraseña no controlados;
   - texto nunca como HTML;
   - nada de la cuenta ni ningún secreto en `localStorage`. La única excepción son las preferencias de la interfaz con valores de una lista cerrada, como la vista de Gestión → Cuentas y los de Ajustes (`useStoredChoice`).

## Estructura de la ventana

- **Menú lateral, seis entradas** (`NAV_ITEMS`; en una ventana estrecha pasa abajo) y, aparte y abajo del todo, **Ajustes** (engranaje, `SETTINGS_ITEM`; en la barra de abajo, el último). Lo demás son pestañas, apartados o acciones dentro de ellas:

  | Menú | Qué es |
  |---|---|
  | **Inicio** | Lo que pide atención, lo que trabaja en el servidor, seguir lo último y soltar un archivo |
  | **Gestión** | Pestañas *Cuentas* (la que abre), *Skills* y *Conversaciones* de este equipo |
  | **Llevar** | Qué (una o varias cosas) y a dónde |
  | **Traer** | Pestañas *De mi servidor* y *De un archivo* |
  | **Servidor** | Pestañas *Sesiones*, *Conversaciones*, *Skills*, *Cuentas*, *Estado* y *Grupos* |
  | **Este equipo** | Preparar, el nombre del equipo y Diagnóstico |
  | *Ajustes* (aparte) | Tema, tamaño del texto, densidad y Acerca de |

- **No se pierde nada:** `App.actions.test.tsx` recorre cada acción de la v0.3.1 y comprueba que sigue accesible.
- **Barra superior:** dónde estás y, a la derecha, el botón de Diagnóstico con su estado ("Todo bien" / "3 avisos"), que lleva a Este equipo. **No hay selector global de herramienta.**
- **Navegar lleva lo elegido** (`NavTarget`): pestaña, herramienta y cuenta, conversaciones o skills marcadas, destino, archivo, o la entrega y su servidor. "Enviar" en cualquier fila abre Llevar con eso ya elegido.
- **Pestañas** (`Tabs`): solo se monta la elegida; se mueven con las flechas; en una ventana estrecha pasan a otra línea.
- **La herramienta sale de la cuenta.** Cada pantalla que necesita una cuenta tiene un `AccountPicker`:
  - un desplegable con las cuentas de todas las herramientas detectadas que pueden hacer esa tarea, agrupadas por herramienta (cabecera con su icono y nombre);
  - elegir una cuenta elige también su herramienta (`{tool, account}`);
  - con una sola herramienta no hay grupos;
  - con una sola cuenta, se muestra sin desplegable;
  - por defecto, la cuenta con la que se llegó (p. ej., desde Gestión → Cuentas) o la principal de la primera herramienta.
- **Cómo se nombra una cuenta, en toda la app:** por su **comando** (`claude`, `claude2`, `codex2`, `agy2`…), en monoespaciada y resaltado, y al lado, en gris, su correo; sin correo, su nombre ("cuenta 2", "cuenta principal"). El comando es lo que la distingue: varias cuentas pueden tener el mismo correo. Un solo sitio lo decide: `accountLabel` (texto: "claude2 · ana@x.es", para títulos de diálogos, nombres accesibles y opciones) y `AccountName` (lo mismo con el comando resaltado), en `lib/accounts.ts` y `components/account/AccountName.tsx`. Se usa en Gestión → Cuentas (filas, tarjetas, menú «…» y sus diálogos), el `AccountPicker` y los resúmenes laterales, Inicio, las filas de conversaciones y su visor, Skills (filas, comparación y papelera), Diagnóstico y las pantallas de éxito. Una cuenta de otro equipo, sin comando aquí, se nombra por su nombre y su equipo ("cuenta 2 de mael@portatil"; en Servidor → Cuentas y al traer una cuenta, "cuenta 2" y "dejada desde mael@portatil"). La CLI hace lo mismo donde nombra una cuenta (`account list` con su columna COMANDO; los planes de exportar, importar e instalar dicen "trabajo (`claude-trabajo`, carpeta …)"), sin cambiar el JSON.
- **Identidad de cada herramienta:** un monograma de dos letras sobre su color (`ToolIcon`; tonos en `src/styles/tools.css`, claro y oscuro). Sin logotipos ni marcas registradas.

  | Herramienta | Nombre visible | Monograma |
  |---|---|---|
  | `claude` | Claude Code | CC |
  | `codex` | Codex | CX |
  | `agy` | Antigravity | AG |
  | `opencode` | OpenCode | OC |

  Las desconocidas usan las iniciales del nombre del backend y los tonos neutros. Las experimentales llevan la insignia "experimental" junto al nombre (`ToolLabel`). El avatar de cada cuenta es su inicial sobre el color de su herramienta.

## Anchos y barra de acciones

- **`Page` usa todo el ancho**, con un margen que crece con la ventana (`--gutter`); el tope (240 rem) solo se nota por encima de 4K. Los párrafos no pasan de unos 80-90 caracteres.
  - `full`: listas y paneles (Inicio, Gestión, Servidor, Este equipo).
  - `form`: Llevar, Traer y los asistentes de Servidor. Los apartados (`FlowGrid`) van en una columna, en el orden en que se leen, con el panel lateral a la derecha: así no quedan huecos (dos columnas de apartados de distinto alto los dejaban). Solo con ≥ 84 rem de formulario (sin panel lateral en una ventana grande, o en 4K) van en dos. Las opciones grandes (`ChoiceRow`) van en fila con ≥ 42 rem y, si no, una debajo de otra.
- **Panel lateral** (`WizardAside`). Con ≥ 60 rem de contenido, una pantalla `form` muestra a la derecha, fijo y de `clamp(16rem, 24 %, 28rem)`, "Resumen" (lo elegido) y "Qué pasará después" o "En el otro equipo", con los mismos pasos que dirá el éxito. Repite lo del formulario, nunca añade nada imprescindible.
- **Lista y detalle** (`SplitView`, `Detail`). Gestión y Servidor abren "Ver" al lado de la lista si la zona de la lista mide ≥ 74 rem (ventanas de unos 1500 px) y, si no, en un diálogo. El detalle mide `clamp(35rem, 45 %, 76rem)`; con ≥ 160 rem el hueco está siempre, con un aviso de qué pulsar, para que la lista no cambie de forma al abrir uno. Lo que el CSS no puede decidir (dónde se abre un diálogo o un panel) lo mide `useWide`, que deja de mirar al desmontarse. El panel no es modal: recibe el foco, Escape lo cierra y el foco vuelve a quien lo abrió. Cambia de una cosa a otra al redimensionar.
- **Columnas.** Inicio: una; dos con ≥ 62 rem de pantalla, que se llenan por separado: a la izquierda "Pide atención" y "Trabajando en tu servidor"; a la derecha "Seguir lo último" (6 conversaciones en vez de 3) y soltar un archivo. Gestión → Conversaciones: con ≥ 80 rem de lista, cuenta, proyecto, último uso, mensajes, estado y tamaño en su columna. Cuentas: una columna por herramienta. Servidor → Estado: una, a todo el ancho (el servidor, la franja "De un vistazo" y su estado). Este equipo: dos con ≥ 66 rem, la del diagnóstico algo más ancha (1 : 1,3). Entregas y grupos: rejilla que se ajusta sola; las celdas de una franja crecen hasta llenar su fila, sin huecos al final.
- **Se decide con container queries** (`main`, `page`, `form`, `list`), no con el tamaño de la ventana, salvo el menú: barra abajo (< 640 px), iconos (< 1024 px) y, desde ahí, con nombres y más ancho cuanto mayor es la ventana (`clamp(14rem, 8rem + 6.5vw, 20rem)`: unos 266 px a 1920); desde 1280 px sus entradas son más altas y con letra e icono algo mayores. Todo mide en rem y la letra base crece con la ventana: 16 px hasta 1440 px de ancho, 17,6 a 1920 (texto de 15,4 px y títulos de 26 px), 19,7 a 2560 y 20,8 desde unos 2900, sobre el tamaño del usuario y multiplicado por el tamaño del texto de Ajustes.
- **Diálogos.** Miden en rem y crecen algo con la ventana: los normales `clamp(32.5rem, 28vw, 42rem)`, los grandes `clamp(40rem, 36vw, 54rem)`, el visor de un chat `clamp(57.5rem, 72vw, 88rem)` y el de una skill `clamp(54rem, 66vw, 84rem)`; en un móvil, casi todo el ancho.
- **Alto** (`Page fill`, variante `fill`). Gestión y Servidor, con ≥ 50 rem de alto, llenan la ventana: la cabecera y las pestañas se quedan y se desplaza la lista o el panel. Con menos alto se desplaza la pantalla entera. Nunca hay dos barras, salvo una lista virtualizada en una ventana baja.
- **`ActionBar`:** el botón principal va en una barra pegada abajo, siempre visible, con a la izquierda qué falta o qué va a pasar. El botón dice lo que hace: "Crear archivo con 2 conversaciones", "Subir todo a vps". Gestión la usa para lo marcado ("Con las marcadas").
- **Desplazamiento.** Se desplaza `Page`, dentro de `<main>`, no la ventana. Su contenido es `relative`: los inputs ocultos de Radix se posicionan dentro y no desplazan la ventana. Nada se desplaza de lado (lo comprueban las capturas).
- **`PanelBar`:** cada pestaña empieza con una línea de qué se ve y sus acciones ("Volver a mirar"…).

## Apartados numerados (`FlowSection`)

Llevar, Traer y los asistentes son **una sola pantalla con apartados numerados**:

- Cada apartado lleva su número (o ✓ si está hecho), su título y una línea de qué se decide.
- Con un valor por defecto, sale **plegado con su resumen** y "Cambiar"; abierto, "Hecho".
- Lo que aún no toca sale **en gris** con solo su título.
- Lo que hay que hacer ahora tiene el borde de acento.
- Mientras se ve el éxito, los apartados de arriba se quitan (`useDone`).

## Inicio

0. **"Lo que te queda"** (a todo el ancho, arriba): una tarjeta por cuenta con lo que le queda en cada límite (5 h, semana…), cuándo se renueva y de cuándo es el dato (`UsageMeters`, `AccountsUsage`). Primero las que tienen dato y luego las de Antigravity, que se preguntan en vivo («Consultar ahora» o solas, según Ajustes); las de herramientas que ni lo apuntan ni se les puede preguntar (OpenCode) no salen, y si no queda ninguna no sale la sección. "Ir a Cuentas" lleva a Gestión → Cuentas.
1. **"Pide atención":** preparar el equipo, cuentas sin sesión, avisos de Diagnóstico y del servidor, cada uno con su botón. Sin nada: "Todo en orden: nada te pide hacer algo ahora."
2. **"Trabajando en tu servidor"** (`HandoffStatus`; sin servidor no sale): una tarjeta por trabajo pasado desde este equipo, con su estado, "Traer de vuelta" y "Copiar comando para verlo". "Ver sesiones" lleva a Servidor → Sesiones. Sin ninguno, "Pasar un trabajo".
3. **"Seguir lo último":** las 3 conversaciones más recientes (6 si Inicio va en dos columnas) de todas las cuentas, con su estado, "Copiar comando", "Enviar" y, si se puede, "Pasar al servidor". Si su herramienta tiene varias cuentas, dice de cuál es (`AccountName`).
4. **Soltar un archivo:** "Suelta aquí cualquier archivo de copysse". `DetectFile` mira el contenido y abre Traer → De un archivo. Es el único "importar archivo" fuera de Traer.

## Gestión

Pestañas, en este orden: **Cuentas** (la que abre si no se pide otra), **Skills** y **Conversaciones** (pedido del usuario, 2026-12-14).

### Conversaciones

Las de este equipo, de todas las herramientas y cuentas (`ChatsList`; no se conecta).

- **Fila:** título, herramienta, cuenta (por su comando, si su herramienta tiene varias), proyecto, último uso, mensajes, tamaño y estado: abierta ahora, trabajando en el servidor, al día, solo aquí, cambió aquí / allí o se separaron. Lo que lleva **≈** es aproximado; "Ver" da los datos exactos. Con muchas, solo se pintan las visibles.
- **Buscar, filtrar y ordenar:** título o carpeta; cuenta, proyecto, estado y antigüedad; por uso, tamaño, mensajes o creación. Lo marcado que el filtro oculta sigue marcado y se dice.
- **Acciones:** "Ver", "Enviar ▾" (a mi servidor, a un archivo, pasar el trabajo al servidor) y, en "…", "Continuar…", "Traer el trabajo de vuelta…" y "Borrar…". Con varias marcadas, Enviar (si son de una sola cuenta) y Borrar.
- **Ver:** los datos y **el chat**, de solo lectura y por páginas (`ChatReader`). El texto es texto, nunca HTML; las salidas de herramientas van plegadas. Si copysse no sabe leer las de esa herramienta, lo dice.
- **Continuar:** el comando para copiar; si está traspasada o abierta, lo avisa antes (también en "Seguir lo último" de Inicio).
- **Borrar:** a la papelera (30 días), con confirmación normal. La abierta, la traspasada o la de una herramienta sin borrado salen desactivadas con el motivo. "Limpiar las que no uso…" dice antes cuántas son y cuáles se quedan.
- **Papelera:** restaurar una o todas, y vaciar (de peligro). Lo que quedó incompleto o choca con algo lo dice, no caduca solo y tiene "Recuperar" (devuelve lo que falta; lo que choca queda al lado, con otro nombre). Mirarla no borra nada: lo caducado se borra al abrir la app, con al menos un día de margen (`lib/trash.ts`).
- **"Abiertos sin conversación conocida":** agentes en marcha aquí que no se sabe qué tienen abierto. Solo se enseñan.

### Skills

Skills, comandos, agentes y reglas de Claude Code, Codex y Antigravity. Los MCP y los plugins todavía no se leen (EXTENSIONES.md §10). OpenCode no está soportado y se dice.

- **Lista, "Comparar cuentas" y Papelera** (`Segmented`; una skill que no está como se guardó se devuelve con "Recuperar"). La comparación dice en cada cuenta "Igual", "Distinta" o "Falta".
- **Fila:** favorita (estrella), nombre, descripción, tipo, origen, "ejecuta código", "lleva secretos", dónde está, tamaño y en qué otras cuentas está.
- **Acciones:** Ver (archivos y contenido), "Copiar a…", Enviar y "Borrar…". **Solo se borra lo tuyo:** no las de plugins, de la nube, del producto ni de un proyecto; lo que no se puede dice por qué.
- Instalar una que **ejecuta código** se confirma, como peligro, viendo qué ejecuta. Una que es también un **plugin** no se instala si no se marca "Instalar también las que son plugins" (`PluginField`, que solo sale si alguna lo es), y se confirma aparte (`ext_plugin`). Los secretos no viajan salvo que se marque, con su confirmación de peligro.

### Cuentas

- **Todas las herramientas con cuentas a la vez**, una sección por herramienta: icono, nombre, "experimental" si lo es, cuántas tiene y "Añadir".
- **Filtro rápido** "Todas · Claude Code · Codex · Antigravity" y conmutador **"Lista / Tarjetas"**, que se recuerda (`localStorage` con try/catch). Las dos vistas comparten la lógica (`useAccountItem`, `accountView`, `PrimaryAction`, `AccountMenu`).
- **De cada cuenta:** avatar, su comando y su correo (`AccountName`; sin correo, su nombre y "Sin correo conocido"), "Principal" o "Por defecto" (como mucho una), conversaciones, "vía llave de acceso" si el correo no lo dio la llave, y su estado: "Sesión iniciada", "Sin iniciar", "Llave guardada (sin comprobar)" o "Sesión cerrada en este equipo".
- **Lo que le queda** (`UsageMeters`): una barra por límite (5 h, semana y, si los hay, los de un modelo), en verde, ámbar por debajo del 30 % y rojo por debajo del 10 %, con cuándo se renueva y de cuándo es el dato. Es lo que apuntó la herramienta la última vez que habló con su servidor: copysse no pregunta a nadie. Sin dato todavía, una línea. Antigravity no lo apunta: «Consultar ahora» le pregunta en vivo (o lo hace solo si en Ajustes se eligió «Automático»), con «Volver a consultar» después. OpenCode: nada.
- **Una acción visible, siempre secundaria**, según el estado: "Volver a copiar mi sesión", "Iniciar sesión" (o "Traer mi cuenta"), "Comprobar", "Usar por defecto" o "Llevar a otro equipo". Lo demás, en "…", con "Detalles" y, salvo en la principal, "Quitar…" (con "Cerrar también la sesión en el servicio" y la confirmación de peligro).
- **"¿Qué hago?"** despliega una línea concreta; p. ej., con la sesión cerrada: "En el otro equipo: Llevar → Cuenta → Copiar mi sesión. Aquí: Traer → De un archivo, con ese archivo."
- **Comprobar con el servicio:** antes se explica que gasta un poco de la cuota. Nunca se dice "Verificado".
- **"Añadir cuentas":** herramienta, cuántas, vista previa de los nombres (`claude2`, `claude3`…) y "Ponerle un nombre propio". Una sola confirmación. Cada cuenta extra tiene su lanzador en la carpeta de comandos del usuario.

## Llevar

1. **"Qué":** casillas *Conversaciones*, *Skills* y *Cuenta*; **se pueden marcar varias**. Se llega con conversaciones marcada, o con lo que diga quien abrió la pantalla.
2. **"A dónde":** *Mi servidor (vps)* (recomendado si lo hay), *Archivo* u *Otro equipo por SSH*. Lo que no vale para lo marcado sale desactivado y dice por qué: **por SSH solo va la cuenta** ("Solo lleva la cuenta: desmarca lo demás"; sin la cuenta, "De momento, solo para la cuenta").
3. Debajo, los apartados de cada cosa.

**Con una sola cosa**, cada flujo tiene su botón, su resumen y su éxito. **Con varias** (contrato `sendPart.ts`: cada flujo dice su resumen, qué le falta, cuántos apartados pinta y cómo se arranca):

- los apartados van bajo el nombre de cada cosa, numerados de corrido, y hay **un solo botón** ("Subir todo a vps", "Crear 2 archivos": un archivo por cosa). La barra dice lo que le falta a la primera que no está lista ("Cuenta: falta la frase de entrega.") y las casillas de "Qué", lo elegido de cada una;
- se hacen **una tras otra** (`useSendQueue`), cada una con su diálogo ("Llevar skills (2 de 3)"), su plan y sus confirmaciones. Las frases se sacan de sus campos en su turno;
- **si una falla, se sigue con las demás**; si se cancela (o se dice que no), las que quedan no se empiezan;
- al final, **el resultado de cada una**: "Hecho", "No se completó", "Cancelado" o "Sin empezar", con lo que dijo el backend y la ruta del archivo. La marca verde solo sale si todo se hizo. "Volver a lo que falta" deja marcado solo eso, con lo elegido;
- las conversaciones van a tu espacio personal: a un grupo se llevan solas (antes hay que ver lo que verá el grupo).

### Conversaciones

- **"Cuáles":** cuenta, proyecto y búsqueda; la lista con título, fecha, tamaño y "abierta ahora"; **"Marcar todas (N)"** sobre las que se ven (a medias si solo algunas). Si ya venían marcadas, plegado con su resumen. Se conservan al cambiar de destino.
- **A mi servidor:** sin frase (ya conectado). Con grupos, "En qué espacio"; a un grupo, la vista previa de lo que verá.
- **A un archivo:** "Para quién es y qué incluir" (la casilla "Es para otra persona" tapa lo que copysse reconoce; memoria y checkpoints, sin marcar) y "Dónde se guarda".

### Skills

De una cuenta cada vez (lo de otras "irá aparte"). Al servidor, "Subir también las que se separaron"; a un archivo, la ruta. "Con los secretos", sin marcar: al archivo pide una frase y al servidor, la confirmación de peligro. También se pueden copiar a otra cuenta de este equipo. Lo que no puede ir a ese destino dice por qué.

### Cuenta

1. **"Cuenta":** `AccountPicker`.
2. **"Cómo llevarla":** plegado en **"Copiar mi sesión"** (recomendado; avisa de que los dos equipos comparten la sesión). En "Opciones avanzadas (requieren navegador)": **"Llave de acceso"** e **"Iniciar sesión en el otro equipo"**.
3. Con la llave y sin una guardada, **"Crear la llave"**: automático y, si falla, a mano.
4. **Destino:**
   - **Archivo:** la ruta y la frase de paso dos veces (mínimo 12). **Siempre con frase.**
   - **Mi servidor:** la casilla **"Proteger con una frase extra (recomendado)", encendida por defecto** (`EMPTY_SEND.phrase`, con prueba propia), "Caduca en" (24 h), "Un solo uso" y la frase de entrega dos veces. **Al apagarla**, los campos se vacían y se ocultan y un aviso rojo dice lo que se pierde (quien entre en uno de tus equipos conectados, o robe la llave del espacio, y llegue al servidor puede usar la cuenta). Se envía `noPassphrase: true` y frase vacía, y el backend lo confirma además como peligro (`no_delivery_passphrase`). Con "Copiar mi sesión" avisa de la rotación y recomienda la llave.
   - **Otro equipo por SSH:** `usuario@equipo`; requisitos a la vista. La frase no interviene.

Éxito: dónde quedó y los pasos en el otro equipo (con la frase de entrega o sin ella).

`authModes` de Claude es `["creds", "token"]` en todos los sistemas.

## Traer

Sin servidor se abre en "De un archivo".

### De mi servidor

1. **"Qué":** conversaciones, skills o cuenta (una cada vez).
2. Según qué:
   - **Conversaciones:** las de tu espacio y tus grupos que no están aquí o allí son más nuevas; el éxito da el comando para continuar cada una (la de otra persona del grupo, como rama tuya).
   - **Skills:** cuáles (con Ver, que no instala nada, y lo que ejecuta código), dónde se instala y si se reemplaza lo distinto.
   - **Cuenta:** "La entrega" (las pendientes; la pedida desde Servidor → Cuentas o la más reciente, ya elegida), "Frase de entrega" y "En qué cuenta se instala" ("Según la entrega"). **Una entrega sin frase nunca viene elegida**, aunque sea la más reciente: hay que marcarla, se avisa en rojo y la confirmación de peligro (`unverified_delivery`) dice de quién dice ser y que no se puede comprobar. Si la elegida deja de estar pendiente, se dice y no se pasa a otra. Una frase incorrecta deja la entrega en su sitio.

### De un archivo

1. **"El archivo":** soltar o elegir; `FileCard` dice qué es según su contenido.
2. Lo siguiente depende del tipo, no de con qué se llegó (`ImportFlow`):
   - **Cuenta** (`.copysse-auth`): su frase de paso y en qué cuenta ("Según el archivo").
   - **Conversaciones:** "Revisa el contenido", "Dónde está el proyecto en este equipo" y "Qué más traer" (memoria, checkpoints y, en avanzadas, otra cuenta, reemplazar, no corregir rutas y solo simular).
   - **Skills:** qué trae el archivo, con lo que ejecuta cada una y "Ver" (`ExtInspect`, sin instalar nada), dónde se instala, reemplazar y los secretos (con su frase).

Si la cuenta de destino ya tiene sesión, el backend pregunta con una **elección** (`op:choose`): "Reemplazar `claudeN` (email)", "Agregar como cuenta nueva" o cancelar. La recomendada es la indicada; si no, la del mismo email; si no, "nueva". Al reemplazar se pregunta si olvidar una llave que taparía las credenciales y se avisa de las sesiones abiertas. El éxito dice con quién quedó iniciada y cómo abrirla, con "Ver estado" y, si falta, `SetupNotice`.

## Servidor

Con varios servidores tuyos, un conmutador en la cabecera. Sin servidor ni grupo, para qué sirve y "Preparar mi servidor", "Unirme a un grupo" o "Crear un grupo". Las pestañas que necesitan uno tuyo lo dicen si solo hay grupos (`NoOwnServer`). Lo que no se pudo leer lo dice en su sitio y lo demás se ve igual.

### Sesiones

Se pregunta al copysse del servidor (`ServerSessions`). Si falta o es antiguo, un aviso dice qué no se ve y ofrece instalarlo o actualizarlo.

- **"Trabajos pasados al servidor",** desde cualquier equipo: estado, de qué equipo, cambios y última actividad (uno cuyo estado no se puede leer lo dice, y nada suyo se para ni se borra); "Traer de vuelta" (solo desde el equipo que lo pasó), "Entrar…" (la orden para la terminal), "Ver" y "Parar…" (de otro equipo, de peligro).
- **"Conversaciones abiertas allí"** sin copysse: Ver, "Parar…" (de peligro) y, con "Ver también las cerradas", "Borrar…" (a la papelera de allí).
- **"Procesos sin copysse":** agentes cuya conversación no se sabe; "Parar…" si se puede nombrar.
- **"Pasar un trabajo al servidor"**, abajo.

### Conversaciones

- **"Dónde: Mi espacio · Grupo acme"**, si hay donde elegir, y la cuenta de este equipo.
- **"Guardadas allí"** (lo que de verdad está en el servidor) y **"Solo aquí"**, con sus recuentos.
- **De cada una:** herramienta, proyecto, versiones, tamaño, cuándo y quién la subió, y su estado con las palabras de `present` (nunca "fork" ni "rev"). "Ver" la baja y la descifra aquí sin guardarla, también una versión anterior; "Subir" o "Traer" si toca (las dos si se separaron); "Versiones"; y **"Borrar del servidor…"**, de peligro, que avisa si puede ser la única copia o si allí hay partes que aquí faltan (no se ofrece para lo que no se puede borrar desde este equipo, como lo de otras personas de un grupo, y se dice por qué). La copia de este equipo no se toca.
- La barra cuenta las dos pestañas: "Subir 3", "Traer 2". Una subida o bajada que falló se queda a la vista hasta volver a intentarlo.
- **A un grupo**, antes de subir, "Compartir con el grupo acme": cada conversación con cómo empieza y sus **posibles secretos** (tipo y recuento, nunca el valor), los avisos del backend y "Subir también mis instrucciones del agente y la memoria de cada proyecto" (sin marcar; al marcarla avisa en rojo). Sin tu consentimiento, "Subir" sale desactivado con "Ir a Grupos".
- **Antigravity** es experimental: se avisa y traerla pide confirmación de peligro.

### Skills

Lo subido a tu espacio personal (nunca a un grupo), con su estado frente a este equipo, favorita, Ver (sin instalar), "Bajar a…" (cuenta y si se reemplaza) y "Borrar del servidor…" (de peligro, atado a la versión vista).

### Cuentas

Las entregas de cuenta (`Deliveries`, sin secretos), las pendientes primero:

- **De cada una:** herramienta y cuenta, llave o "Copiar mi sesión", de qué equipo y cuándo, cuándo caduca, si vale para varios equipos, dónde se instaló, "Con frase" o "Sin frase" y "Pendiente", "Usada" o "Caducada".
- **"Bajar a este equipo"** (solo las pendientes) abre Traer → De mi servidor → Cuenta con esa entrega y ese servidor. **"Quitar"** (`StartDeliveryRemove`) lo confirma el backend y no toca la cuenta de ningún equipo.
- "Subir una cuenta" abre Llevar.

### Estado

- La tarjeta del servidor ("Quitar de este equipo…", con "Borrar también todo lo que hay en el servidor", de peligro) y "Añadir servidor".
- **De un vistazo:** copysse (allí y aquí, con "Instalar" o "Actualizar"), usuario (dedicado, sudo), claude, codex, tmux, git y espacio, en una sola caja con las celdas separadas por una línea (`StatusGrid`).
- `server check` con los componentes de Diagnóstico: lo que pide atención (el sudo, en rojo) con su arreglo y lo correcto plegado.

**Preparar mi servidor** (asistente): "Con qué usuario entrará copysse" (uno que ya tengo, o crear el dedicado con un administrador, que se usa una vez), "Dónde está tu servidor", "Qué hará copysse" y "Frase de tu espacio" dos veces. Con el dedicado, el diálogo enseña la orden como root y su confirmación de peligro; la contraseña de sudo llega como dato secreto. La huella del servidor la acepta el usuario en una terminal, nunca copysse.

### Grupos

Para pasarse conversaciones entre personas (docs/SERVIDOR.md §4 y §14). Cada grupo vive en su propio usuario del servidor (`copysse-<grupo>`), cifrado con la frase del grupo.

- **Cabecera:** "Unirme a un grupo" y "Crear grupo". Sin grupos, se explica quién lo crea y qué pedirle.
- **Una tarjeta por grupo** registrado en este equipo:
  - nombre, estado con punto de color ("Compartiendo", "Falta tu consentimiento", "Aún no te has unido"), dónde vive (`copysse-acme@vps…`) y cuántas conversaciones;
  - los **miembros** como insignias, con la nota de que cada nombre es declarado, no una firma (quién entra lo decide su llave);
  - la acción que toca: "Ver conversaciones" (lleva a Conversaciones en ese grupo); sin consentimiento, además, **"Dar mi consentimiento"** (`team join` sin frase: la llave ya está aquí) con la confirmación de peligro; sin unirte, "Unirme…" (el asistente, con el grupo ya puesto);
  - plegado, **"Administrar miembros"**, para quien administra el servidor: "Añadir miembro…" y "Quitar miembro…". Un diálogo pide el administrador (`usuario@equipo`, una vez, no se guarda), el nombre de su llave y, al añadir, su llave pública (`.pub`, con "Elegir su llave pública…"); al quitar avisa de que se cortan sus sesiones, de que lo que ya trajo sigue en su equipo y de que su nombre sigue en la lista. Después, el diálogo de la operación: la orden como root, la confirmación de peligro y, si hace falta, la contraseña de sudo en un campo de contraseña.
- **"Crear un grupo"**, en apartados numerados y sin panel lateral:
  1. "Dónde vivirá el grupo": el administrador del servidor (no aparece si el servidor de ese grupo ya está registrado aquí);
  2. "El grupo": nombre (minúsculas, números y guiones, hasta 24; dice el usuario `copysse-<grupo>`) y "Tu nombre en el grupo (opcional)";
  3. "Qué hará copysse": el usuario sin contraseña ni sudo, cada miembro con su llave limitada al almacén del grupo, tu llave como primer miembro, cifrado que el servidor no lee y las personas del grupo sí, y el consentimiento;
  4. "Frase del grupo" dos veces ("Quien la tenga leerá todo el grupo: dásela a cada miembro por un canal seguro").

  Botón: "Crear grupo". Un grupo en el que ya estás no se vuelve a crear. El diálogo enseña la orden como root y su confirmación de peligro y, después, el consentimiento (`team_share`, "Entiendo el riesgo"). Éxito: "Grupo acme creado", con dar la frase, añadir a cada miembro con su llave pública y compartir conversaciones.
- **"Unirme a un grupo"**: "El grupo" (nombre y tu nombre), "Dónde está el grupo" (el equipo del servidor, sin usuario: copysse entra como `copysse-<grupo>`; no aparece si ya está registrado), "Antes, tu llave" (pasar al administrador el archivo `.pub`, nunca el otro) y "Frase del grupo" (una vez; ya unido, puede ir vacía). Botón: "Unirme al grupo". Éxito: "Ya estás en el grupo acme", con traer lo de los demás (como rama) y compartir.

### Pasar el trabajo al servidor

El agente sigue una conversación en tu servidor, en tmux, mientras este equipo descansa (docs/SERVIDOR.md §5, §8 y §17). Se abre desde Servidor → Sesiones, Inicio o Gestión (con esa conversación ya elegida). La cuenta elige la herramienta (Claude Code y Codex, nunca las experimentales).

1. **"Proyecto":** la cuenta de este equipo y las carpetas recientes de sus conversaciones (la más reciente marcada), con cuántas tiene cada una, y "Elegir otra carpeta…". Cambiar de cuenta vuelve a empezar por aquí.
2. **"Conversación":** las del proyecto (también de sus subcarpetas), la más reciente marcada. La que está **abierta ahora** sale desactivada con "Abierta ahora" y "Ciérrala cuando termine su respuesta y vuelve aquí".
3. **"Servidor":** el tuyo (con varios, un desplegable). Sin servidor, un aviso con "Preparar mi servidor". Si el usuario no consta como dedicado (`sharedUser`), un aviso ("El agente podrá leer todo lo de este usuario (llaves, otros proyectos)") con cómo crear uno dedicado; el resumen lateral lo repite y antes de pasar se pregunta como confirmación **normal**. Que pueda hacerse root sale aparte, en rojo, en "Comprobación".
4. **"Qué se lleva de tu código":** "Tu código con git" (recomendado; con cuántos cambios sin guardar, sin tocar tu rama ni tu índice) o "El árbol entero" (para carpetas sin git; si no hay git, es la única).
5. **"Tu cuenta allí":** "Automático" (recomendado; dice lo que decidió: nada si allí hay sesión o tu llave), "Llevar mi llave de acceso" (desactivada si no hay llave guardada, con dónde crearla) e "Iniciaré sesión yo allí". En "Opciones avanzadas", la cuenta del servidor. "Copiar mi sesión" no se ofrece: dejaría la sesión entera en el servidor.
6. **"Archivos extra":** "No se llevan: .env, .env.local", cada uno con su botón para añadirlo, y "Elegir otro archivo…" (dentro del proyecto). Los añadidos salen en rojo con "Quitar": se confirman aparte, como peligro.
7. **"Comprobación":** se hace sola con lo elegido (`HandoffPreview`), con los componentes de Diagnóstico. Si copysse falta allí o es antiguo, **"Subir copysse"** sube el que va junto a la app (con su confirmación); "Corregir permisos" como en Estado. Si el proyecto ya está en el servidor, "Reemplazar el trabajo que hay allí". "Volver a comprobar".

Botón: "Pasar el trabajo al servidor", activo solo si nada falla; la barra dice qué falta ("Al servidor le falta algo: mira «Comprobación».", "Antes verás lo que se lleva y lo confirmarás."). El diálogo enseña el plan y las confirmaciones: la normal y, de peligro, los archivos con secretos y reemplazar. Éxito: **"El trabajo sigue en vps"**, con el comando para ver el agente, "Copiar comando para ver el agente" y los pasos: verlo en una terminal (o en SSHorus), no abrir la conversación aquí y "Inicio → Trabajando en tu servidor → Traer de vuelta".

**Traer de vuelta** (desde la tarjeta de Servidor → Sesiones o de Inicio): una pantalla con "Lo que va a pasar" ("Se traen 5 cambios y la conversación «…». Lo que cambiaste aquí se conserva; si los dos tocasteis lo mismo, lo marcamos en el archivo para que elijas"), "El agente" (si sigue trabajando, "Cerrar el agente si sigue trabajando" es obligatorio, con el comando para verlo y cerrarlo tú) y "Qué queda en el servidor" ("Dejar la carpeta de trabajo en el servidor" y, si viajó la llave, "Dejar mi llave de acceso en la cuenta del servidor"). Botón: "Traer de vuelta"; después, el plan y la confirmación.
- Sin conflictos: "El trabajo ya está aquí", cuántos archivos y adónde, sin commit, con revisarlos, qué pasó con la conversación y si el servidor quedó limpio.
- **Con conflictos:** "El trabajo ya está aquí, con 2 archivos que revisar": qué pasó en llano (los dos cambiasteis lo mismo y copysse no elige por ti), la lista de archivos con la carpeta del proyecto ("Copiar la carpeta del proyecto"), "Cómo seguir" (con git, las marcas `<<<<<<<`, `=======` y `>>>>>>>`, arriba lo tuyo y abajo lo del servidor; con el árbol entero, el `<archivo>.servidor` al lado) y, plegado, "Nada se ha perdido": el respaldo `antes-de-volver` y la rama `copysse/vuelta-ID`.

## Este equipo

Primero lo que falta por preparar, después el nombre del equipo y Diagnóstico.

**Preparar este equipo:**
- Todo lo que hace falta, a la vista y ya marcado, en tres grupos: "Hace falta", "Opcional" y "No se puede hacer desde aquí" (bloqueado, con "Por qué no se puede").
- "Preparar" con una sola confirmación, y "Ahora no". La barra dice si algo necesita permisos de administrador.
- La primera vez que se abre la app en el equipo, se abre "Este equipo".
- **Equipo ya listo:** "Este equipo ya está listo" y, plegado, lo que ya está en su sitio. Los avisos de las demás pantallas (`SetupNotice`) no salen.

**Nombre de este equipo** (`DeviceShow`, `StartDeviceRename`): el nombre fijo con el que aparece en lo que sube, aunque cambie el de red, y los que tuvo antes. "Cambiar el nombre…" abre un diálogo; no pide confirmación (lo ya subido conserva el nombre de antes, que queda como alias). Un nombre que no vale lo dice el backend.

**Diagnóstico:**
- Un resumen: "Todo bien." o "3 avisos que revisar.", con una línea de cuántos se arreglan con un clic. "Volver a comprobar" va en su cabecera.
- **"Requiere atención":** avisos y errores agrupados por herramienta, cada uno con:
  - título;
  - qué significa y si importa;
  - dónde está;
  - botón de arreglo cuando hay una solución segura (`StartFix`; el texto lo da `fixLabel`).
- **"Opcional":** lo que no hace falta para usar la app (p. ej., "Instalar comando de terminal").
- **Lo correcto, plegado** por herramienta ("✓ 8 comprobaciones correctas").
- **Iconos y color, no palabras repetidas.** Nada de "Correcto:" o "Aviso:" encima de cada línea. El nivel va en `aria-label`. Los iconos de nivel son los mismos en las líneas, los avisos y los toasts (`LevelIcon`).

## Ajustes

Abajo del todo en el menú, aparte de las seis tareas. Se aplica al momento, sin recargar, y se recuerda en este equipo (`useAppearance`, `useStoredChoice`, valores de lista cerrada; nada de cuentas ni secretos). Cada ajuste es una fila con qué es a la izquierda y sus opciones como tarjetas a la derecha, alineadas en tres columnas.

- **Tema:** *Sistema* (por defecto; sigue el modo claro u oscuro del equipo, también si cambia con la app abierta), *Claro* u *Oscuro*.
- **Tamaño del texto:** *Normal*, *Grande* (× 1,125) o *Más grande* (× 1,25). Escala toda la interfaz (todo mide en rem), así que las disposiciones pasan antes a las de una ventana más pequeña.
- **Densidad:** *Cómoda* o *Compacta* (la unidad de espacio de Tailwind, `--spacing`, baja de 0,25 a 0,22 rem).
- **Acerca de:** la versión (`productVersion` de `desktop/wails.json`), la licencia (MIT) y el enlace al código con "Copiar enlace": copysse no abre el navegador.

Se aplican como atributos de `<html>` (`data-theme` = light | dark, `data-text`, `data-density`; `lib/appearance.ts`) que lee `globals.css`. Un script en `index.html` hace lo mismo **antes del primer pintado**, para que la app no destelle en claro al abrirse en oscuro; `appearance.test.ts` comprueba que decide lo mismo que la app.

## Diálogos de operación

`OpDialog` muestra cada operación larga:
- "Lo que va a pasar" (`op:review`);
- la pregunta;
- el progreso ("Trabajando…", con Cancelar);
- el resultado ("Terminado", "Cancelado" o "No se completó"), con su explicación si falló.

Reglas:

- **El foco vuelve** al sitio desde el que se abrió, también si fue desde un menú (`components/ui/dialog.tsx`).
- **Salir de la pantalla cancela** su operación en curso. Una pregunta sin respuesta en 30 minutos termina la operación.
- **Cuerpo desplazable y pie fijo.** Las acciones (`DialogFooter`) van siempre abajo, a la vista, aunque el plan o la lista de opciones sean largos o la ventana baja. Se declaran junto a su pregunta, pero se pintan en el pie.
- **Confirmación** (`op:confirm`): el foco empieza en "No". Con `danger`, el "sí" es un botón rojo ("Sí, continuar") que solo se activa tras marcar "Entiendo el riesgo".
- **Elección** (`op:choose`): opciones grandes de tipo radio, con la recomendada preseleccionada, con el foco e insignia "Recomendado". Solo "Continuar" elige. Los ids se devuelven tal cual.
- **Enter y Escape nunca confirman ni eligen.** Escape responde "No", cancela o cierra lo terminado.
- **Dato pedido** (`op:input`): campo no controlado que se vacía al enviar.
- **Enlaces** (`op:open_url`): copysse nunca abre el navegador solo, porque la herramienta ya lo abre y saldrían dos pestañas. Se muestra el enlace con "Abrir enlace".
- Cuando la pantalla enseña el éxito (o el error junto al campo), el diálogo se cierra solo.

## Pantallas de éxito (`SuccessPanel`)

- Título con ✓, una línea de qué se hizo y lo concreto: el archivo con "Copiar ruta", los comandos para continuar, la cuenta…
- **`NextSteps`:** los pasos siguientes numerados, con nombres de pantallas y botones en negrita.
- Las líneas del backend van plegadas en "Detalles" y las acciones, al pie. Al aparecer, el foco va al título.
- Si no salió todo (varias cosas a la vez), **no** se usa: el resultado va sin la marca verde.

## Nombres de pantallas en los textos

Los mensajes del backend nombran el menú de ahora (`internal/present/hints.go`): "Gestión → Cuentas → Iniciar sesión", "Llevar → Cuenta → Llave de acceso", "Traer → De un archivo", "Servidor → Sesiones", "Servidor → Grupos", "Este equipo → Olvidar llave no válida". Los de la terminal siguen siendo comandos.

## Estilo

- **Sistema de diseño:** Tailwind v4 y primitivas de Radix al estilo shadcn/ui, con Inter incluida en la app y tokens en `src/styles/globals.css`.
- Letra base de 0,875 rem (14 px en una ventana normal, 15,4 a 1920), títulos de pantalla de 1,5 rem, un color de acento y tema claro u oscuro: el del sistema (`prefers-color-scheme`) o el elegido en Ajustes.
- **Estados:**
  - vacíos con explicación y acción;
  - carga con esqueletos (nunca bloquea);
  - errores en lenguaje llano con "Qué hacer".
- **Rendimiento:**
  - caché de lecturas que muestra lo guardado y refresca en segundo plano, y que se invalida tras cada operación;
  - listas largas virtualizadas (las de conversaciones de este equipo; las de Servidor, Traer y la papelera, todavía no);
  - sin sondeos periódicos; las páginas de un chat se sueltan al cerrar el visor.
- **Accesibilidad:**
  - cada región tiene nombre;
  - los botones de cada cuenta llevan la cuenta en su nombre accesible;
  - todo se puede hacer con teclado o con el ratón.
- **Capturas de referencia:** `npm run screenshots`, en claro y en oscuro, a 1280×800, con `--size 960x640` para otros tamaños y `--only <nombre>` para algunas. `--sizes all` las hace de 390×844 a 3840×2160 y, además, redimensiona en vivo; falla si algo se desplaza de lado, se corta, tiene dos barras o, desde 1920, usa menos del 85 % del ancho (`scripts/layout-checks.mjs`). Las `01`-`22` son las pantallas, sus pestañas y Ajustes; `30`-`39`, los asistentes, llevar varias cosas y el nombre del equipo; `40`-`51`, detalles de cada flujo; `60`-`63`, diálogos.

## Reglas de backend que la app da por hechas

- **"Copiar mi sesión" es el modo de llevar una cuenta** (credenciales, `authMode` creds) y se llama así en todas partes: la app, `present`, los adaptadores, la ayuda de la CLI y estos documentos. `auth export` y `auth send` usan `--mode creds` por defecto; la llave solo con `--mode token`.
- **Sesión cerrada en este equipo:** si una cuenta en modo creds deja de tener sesión, `Account.sessionClosed` es `true`. Diagnóstico da un aviso por cuenta (`account.session`) con la misma pista y sin botón de arreglo.
- **Nombres de archivo que dicen qué contienen:**
  - conversaciones: `conversaciones-<proyecto>-<AAAAMMDD-HHMM>.copysse`;
  - cuenta: `cuenta-<herramienta>-<cuenta>-<AAAAMMDD-HHMM>.copysse-auth`.
- **La llave nunca se muestra, nunca cruza el puente y nunca se guarda en un log.** El método automático ejecuta `claude setup-token` en una pseudo-terminal (ConPTY en Windows); es EXPERIMENTAL hasta verificarlo con uno real.
- **Nombre de las herramientas en el backend:** `DisplayName()` da el nombre del producto sin el id entre paréntesis ("Claude Code", "Codex", "Antigravity CLI", "OpenCode"). La app muestra el suyo (tabla de arriba); la CLI y la TUI usan el id (`agy`) solo donde es lo que se escribe (`--tool`, tablas, comandos).
