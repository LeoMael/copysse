# UX de la app de escritorio

Normativo para `desktop/frontend`. Describe la app tal como es: una revisión que lo contradiga se rechaza o actualiza este documento en el mismo cambio. Última revisión: 2026-11-30.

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

- **Barra lateral**, en cuatro grupos:
  - arriba: Inicio e Importar archivo;
  - "Entre equipos": Llevar mi cuenta, Traer mi cuenta, Llevar conversaciones y Traer conversaciones;
  - "Este equipo": Mis cuentas, Diagnóstico y Preparar este equipo;
  - "Tu servidor": Mi servidor, En tu servidor, Conversaciones en tu servidor, Grupo y Pasar el trabajo (docs/SERVIDOR.md §8).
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
  - Lo tienen Llevar mi cuenta, Llevar conversaciones, Traer mi cuenta (también «Desde mi servidor»), Traer conversaciones, Importar archivo, Preparar mi servidor y Pasar el trabajo al servidor.
  - Repite lo que dice el formulario, nunca añade nada imprescindible: en una ventana estrecha desaparece sin que falte nada.
  - **Sin panel** (Preparar este equipo, pantallas de éxito) **o sin sitio, la columna se centra**: no queda un hueco vacío a la derecha.
- **`ActionBar`:** en los formularios largos, el botón principal va en una barra pegada abajo, siempre visible, con a la izquierda qué falta o qué va a pasar ("Falta la frase de paso.", "Antes lo confirmas."). El botón dice lo que hace: "Crear archivo cifrado", "Crear archivo con 2 conversaciones", "Instalar mi cuenta", "Traer 2 conversaciones".
- **Desplazamiento.** Se desplaza `<main>`, no la ventana. `Page` es `relative`: los inputs ocultos de Radix (radio, select) se posicionan dentro de la pantalla y no desplazan la ventana. Ninguna sección lo repite.

## Inicio: "¿Qué quieres hacer?"

Arriba de todo, solo si hay trabajo en tu servidor, **"En el servidor"** (`HandoffStatus`, una conexión por servidor y ninguna sin traspasos): una tarjeta por trabajo con el proyecto, "en vps", el título de la conversación, el estado con su punto ("En marcha", "Terminó", "Sin sesión", "Sin conexión"), la línea de `present` ("en marcha desde hace 2 h · 5 archivos cambiados") con la última actividad, **"Traer de vuelta"** (abre Pasar el trabajo en modo vuelta) y "Copiar comando para verlo". En la cabecera, "Ver todo lo que hay allí" lleva a En tu servidor. Si no se pudo mirar, una línea lo dice.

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
4. **Este equipo:** Diagnóstico, Preparar este equipo y Mi servidor, cada uno con su resumen y su estado a la derecha ("3 avisos", "Falta 1 paso", "Listo"). Con algún servidor, la cabecera tiene "Ver lo que hay en tu servidor". Mi servidor dice "Sin preparar", "Sin conexión" o lo que diga su revisión ("2 avisos", "Todo bien"), que se guarda unos minutos. Van en tres columnas si hay sitio.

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
   - si hay servidor, **"Por tu servidor y frase de entrega"** (conmutador "Archivo cifrado · Por mi servidor (vps)"; desde Mi servidor llega ya elegido): "Caduca en" (1 h, 6 h, 24 h recomendado, 3 días, 7 días), el aviso "Un solo uso" (se borra al instalarla, va cifrada dos veces y la frase de entrega no se guarda) y la frase de entrega dos veces. Con "Copiar mi sesión" avisa de que, al renovar la sesión, uno de los dos equipos se quedará fuera, y recomienda la llave de acceso con el botón "Usar la llave de acceso"; con la llave, lo confirma. El botón es "Dejarla en mi servidor" y antes llegan las confirmaciones de peligro del backend (quien tenga el servidor y las dos frases puede usar tu cuenta; la rotación de "Copiar mi sesión");
   - o **"Envío directo por SSH"** (`usuario@equipo`), con "Enviar directo por SSH, sin archivo" (no con el servidor).

Panel lateral: cuenta, cómo, archivo o equipo de destino, y "En el otro equipo".

Al terminar, la pantalla de éxito:
- dónde quedó el archivo, con "Copiar ruta";
- los pasos en el otro equipo: "Abre copysse → Traer mi cuenta → elige el archivo → escribe la frase";
- recordar borrar el archivo del USB o del correo.

Por el servidor: "Tu sesión te espera en vps", cuándo caduca y que sirve una sola vez, y en el otro equipo "Traer mi cuenta → Desde mi servidor", la misma frase de entrega y, si aún no tiene el servidor, prepararlo allí con la misma frase del espacio.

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

**Desde mi servidor** (conmutador "De un archivo · Desde mi servidor (vps)", solo si hay servidor; desde Mi servidor llega ya elegido):

1. **"La entrega":** las pendientes (nunca las usadas ni las caducadas), la más reciente ya elegida e insignia "Recomendado": herramienta y cuenta, desde qué equipo y cuándo, si es llave o "Copiar mi sesión" y cuándo caduca. Sin ninguna, qué hacer en el otro equipo.
2. **"Frase de entrega":** un campo de contraseña. Si no es la buena, el error lo dice y la entrega sigue en el servidor.
3. **"En qué cuenta se instala":** como con el archivo, "Según la entrega" o "Elegir la cuenta" (solo cuentas de la herramienta de la entrega).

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
   - "Para quién es": la casilla **"Es para otra persona"** (sin marcar). Al marcarla se tapa lo que copysse reconoce de tus instrucciones, la memoria y los datos de tu cuenta; un aviso dice que podrá leer las conversaciones completas y que antes de crear el archivo verás lo que se tapa y los posibles secretos;
   - "Qué más incluir": memoria del proyecto y checkpoints, cada uno explicado en una línea. Con "Es para otra persona" salen desactivados ("No va en un archivo para otra persona."), sin perder lo marcado;
   - "Dónde se guarda" (`PathField`).

La barra de acciones dice "N conversaciones marcadas · 3.3 MB" y el botón "Crear archivo con N conversaciones". Panel lateral: cuenta, conversaciones y tamaño, archivo y "En el otro equipo".

## Mi servidor

Sin servidor, **"Preparar mi servidor"**, en apartados numerados (`FlowSection`) y con panel lateral:

1. **"Con qué usuario entrará copysse":** dos opciones **al mismo nivel**, "Usar un usuario que ya tengo" (sin administrador ni cambios en el servidor; si pasas el trabajo, el agente podrá leer todo lo de ese usuario) y "Crear el usuario de copysse (necesita administrador)" (elegida al abrir; dedicado, sin contraseña ni sudo; lo recomendado para pasar el trabajo). Para guardar conversaciones valen las dos. Cambiar de opción vacía el destino: uno es tu usuario y el otro, un administrador.
2. **"Dónde está tu servidor":** tu usuario o el administrador (`usuario@equipo` o un nombre de `~/.ssh/config`); del administrador, "un usuario con sudo, o root; copysse lo usa una sola vez". En "Opciones avanzadas", el nombre en copysse (por defecto, el del equipo) y, con tu usuario, "Tu llave ssh (opcional)", la privada, con "Elegir…".
3. **"Qué hará copysse"**, según la opción.
   - **Con tu usuario:** entra con tu llave, sin administrador, y solo crea la carpeta del almacén; guardar conversaciones es de bajo riesgo; pasar el trabajo es distinto y se avisará antes; si ese usuario puede hacerse administrador, se marcará como peligro.
   - **Con el de copysse:** crea el usuario `copysse` sin contraseña ni sudo (solo entra con la llave de este equipo, y un agente que trabaje allí no puede hacerse administrador); el administrador se usa una vez y, si sudo pide contraseña, se pide en un campo de contraseña que no se guarda; desde entonces copysse entra como `copysse@equipo`; la huella del servidor se acepta antes en una terminal, porque copysse nunca la acepta por ti.
4. **"Frase de tu espacio"** dos veces: cifra lo que guardas en el servidor; si ya lo preparaste desde otro equipo, la misma.

Botón: "Preparar mi servidor" o, con tu usuario, "Conectar mi servidor" (`StartServerUse`). Con el de copysse, el diálogo enseña la orden como root y la confirmación de peligro; la contraseña de sudo llega como dato pedido secreto. Con el tuyo no hay nada que confirmar. Éxito: "Tu servidor está listo", con qué usuario entra y lo siguiente (subir conversaciones, prepararlo en tu otro equipo con la misma frase, llevar la cuenta por el servidor).

Con servidor:
- Solo tus servidores personales: los de un grupo (el usuario `copysse-<grupo>`) van en **Grupo**, nunca aquí ni en Inicio, Llevar mi cuenta o Traer mi cuenta.
- Cabecera con "Preparar otro servidor" y "Volver a comprobar"; con varios, un conmutador para elegir cuál ver.
- La tarjeta del servidor: nombre, "Por defecto", con qué usuario entra copysse, "Quitar de este equipo…" y, plegado en "Detalles", el almacén y los espacios. Quitar abre un diálogo con "Borrar también todo lo que hay en el servidor"; después, las confirmaciones del backend (de peligro si se borra). Si era el último, vuelve "Preparar mi servidor" y un aviso dice que se quitó.
- **"Qué puedes hacer":** "Lo que hay en tu servidor" (En tu servidor), Conversaciones en tu servidor, "Compartir mi sesión por el servidor" (Llevar mi cuenta → Por mi servidor), "Traer mi cuenta desde el servidor" (Traer mi cuenta → Desde mi servidor) y "Pasar el trabajo al servidor", en dos columnas.
- **"Estado":** `server check` como Diagnóstico, con los mismos componentes: el resumen ("2 avisos que revisar." o "copysse funciona bien en tu servidor"), "Requiere atención" (el aviso de peligro del sudo, en rojo) con "Corregir permisos", que vuelve a revisar y lo confirma, y lo correcto plegado. Sin conexión, el error con "Qué hacer".

## En tu servidor

Todo lo tuyo que hay allí, en un solo sitio (`ServerShow`; docs/SERVIDOR.md §18). Está en la barra lateral, en Inicio y en Mi servidor. Con varios servidores tuyos, un conmutador; sin servidor ni grupo, lo mismo que en Conversaciones en tu servidor. "Volver a mirar" en la cabecera.

- **"Trabajando allí":** los trabajos que pasaste desde este equipo, con las mismas tarjetas que Inicio (también los que trajiste y se quedaron). Sin ninguno, "Pasar el trabajo al servidor". Con solo grupos, este bloque no sale.
- **"Guardado allí":** solo lo que de verdad está en el servidor, por espacio ("Tu espacio personal", "Grupo acme"), con cuántas conversaciones y cuánto ocupan. Dice dónde está lo que falta por subir. Vacío, "Subir conversaciones".
- **Cada conversación:** título, herramienta, proyecto, "3 versiones" (las que se guardan), tamaño, cuándo se subió y por quién ("ana desde portatil"), quién la creó si fue otra persona, si es una rama, y su estado con las palabras de `present`. Acciones:
  - **"Traer"**, si toca, a la cuenta de aquí donde ya está o a la principal. El éxito es el de Traer conversaciones;
  - **"Versiones":** un diálogo con las guardadas ("La última" y "Anterior", con fecha, quién y tamaño; sin números). Solo se miran;
  - **"Borrar del servidor…":** el plan y una confirmación **de peligro** ("Entiendo el riesgo"). En rojo, "Puede ser la única copia" si no está en este equipo; en amarillo, si el servidor tiene partes que aquí faltan; en el plan, las que no se pudieron comparar; y siempre, que la copia de este equipo no se toca y cuánto se libera. Si falla: "Lo de este equipo no se tocó. Pulsa «Volver a mirar» para ver lo que sigue en el servidor."
- **Límites conocidos:** "Borrar del servidor…" sale también en las conversaciones de otras personas de un grupo (al pulsarlo, se rechaza con su motivo) y cancelar a medias solo dice "Cancelado."
- **Lo que no se pudo leer** (un espacio, un grupo o los trabajos) lo dice en su sitio y lo demás se ve igual.

## Conversaciones en tu servidor

- **"Dónde: Mi espacio · Grupo acme"** (conmutador), solo si hay dónde elegir: tu espacio personal y los grupos a los que ya te uniste en este equipo. Por omisión, tu espacio, o el grupo con el que se llegó (Grupo → "Ver conversaciones"). Sin servidor personal pero con grupos, el grupo es el destino sin conmutador. Los grupos se suman cuando llegan (miran su servidor): no retrasan tu espacio.
- La cuenta de este equipo (`AccountPicker`) y la lista de lo que hay en el destino y aquí, de todos los proyectos, primero lo que pide algo: título, herramienta, proyecto, tamaño, desde qué equipo se subió (en un grupo, quién: `nombre@equipo`) y el estado con las palabras de `present` ("Solo aquí", "Solo en el servidor", "Más nueva aquí", "Más nueva en el servidor", "Al día", "Se separaron: se guardará como copia aparte"). Nunca "fork" ni "rev".
- **Dos pestañas**, "Guardadas allí" (por omisión: lo que está de verdad en el servidor) y "Solo aquí" (no se subió, o se borró del servidor), cada una con su recuento. Vacía, dice cuántas hay en la otra y lleva a ella.
- Cada fila, "Subir" o "Traer" si toca (las dos si se separaron), con el título en su nombre accesible. La barra de acciones cuenta las dos pestañas: "3 conversaciones para subir (2 solo están aquí) · 2 para traer", "Subir 3" y "Traer 2".
- **Una subida o bajada que falló** se queda a la vista en la pantalla al cerrar su diálogo, hasta que se vuelve a intentar.
- Subir a tu espacio: el plan y una confirmación en el diálogo.
- **Subir a un grupo:** antes, el diálogo "Compartir con el grupo acme" con **lo que verá el grupo**: cada conversación con su proyecto, tamaño, cuándo cambió, cómo empieza («Empieza: …») y, si los hay, sus **posibles secretos** (insignia roja "3 posibles secretos" y el tipo de cada uno, "2 asignación *_TOKEN= o *_KEY=, 1 lectura de un .env": nunca el valor); los avisos del backend (rutas de este equipo y la cuenta, en rojo); la casilla **"Subir también la memoria de cada proyecto"** (sin marcar; al marcarla la vista previa se vuelve a pedir y avisa en rojo) y que nunca van las instrucciones globales, credenciales ni extensiones. El botón es "Compartir N conversaciones"; después llegan las confirmaciones del backend: la normal y, de peligro, las que van por primera vez al grupo sin elegirlas una a una (`team_new`) y la memoria (`team_memory`).
- **Sin tu consentimiento en ese grupo**, un aviso lo dice con "Ir a Grupo", y "Subir" sale desactivado; traer sí se puede.
- **Antigravity** sale con un aviso: es experimental en el servidor (en otro equipo solo se reanuda con la misma cuenta) y traerla pide una confirmación de peligro.
- Traer: el plan, la confirmación y, si la carpeta sale de la conversación, la de peligro; el éxito es el de Traer conversaciones, con el comando para continuar cada una y "Copiar". **La de otra persona del grupo** se sigue como rama tuya: su comando es el de rama, debajo dice "Es de ana@portatil: este comando la sigue como rama tuya y la suya no cambia." y arriba un aviso lo explica.
- Sin servidor ni grupo: lo dice y ofrece "Preparar mi servidor" y "Unirme a un grupo".

## Grupo

Para pasarse conversaciones entre personas (docs/SERVIDOR.md §4 y §14). Cada grupo vive en su propio usuario del servidor (`copysse-<grupo>`), cifrado con la frase del grupo.

- **Cabecera:** "Unirme a un grupo" y "Crear grupo". Sin grupos, un vacío que explica quién crea el grupo y qué pedirle (añadir tu llave pública, el nombre y la frase), con los dos botones.
- **Una tarjeta por grupo** registrado en este equipo:
  - nombre, estado con punto de color ("Compartiendo", "Falta tu consentimiento", "Aún no te has unido"), dónde vive (`copysse-acme@vps…`) y cuántas conversaciones;
  - los **miembros** como insignias, con la nota de que cada nombre es declarado, no una firma (quién entra lo decide su llave);
  - la acción que toca: "Ver conversaciones" (lleva a Conversaciones en tu servidor en ese grupo); sin consentimiento, además, **"Dar mi consentimiento"** (`team join` sin frase: la llave ya está aquí) con la confirmación de peligro; sin unirte, "Unirme…" (el asistente, con el grupo ya puesto);
  - plegado, **"Administrar miembros"**, para quien administra el servidor: "Añadir miembro…" y "Quitar miembro…". Un diálogo pide el administrador (`usuario@equipo`, una vez, no se guarda), el nombre de su llave y, al añadir, su llave pública (`.pub`, con "Elegir su llave pública…"); al quitar avisa de que se cortan sus sesiones, de que lo que ya trajo sigue en su equipo y de que su nombre sigue en la lista. Después, el diálogo de la operación: la orden como root, la confirmación de peligro y, si hace falta, la contraseña de sudo en un campo de contraseña.
- **"Crear un grupo"**, en apartados numerados y sin panel lateral:
  1. "Dónde vivirá el grupo": el administrador del servidor (no aparece si el servidor de ese grupo ya está registrado aquí);
  2. "El grupo": nombre (minúsculas, números y guiones, hasta 24; dice el usuario `copysse-<grupo>`) y "Tu nombre en el grupo (opcional)";
  3. "Qué hará copysse": el usuario sin contraseña ni sudo, cada miembro con su llave limitada al almacén del grupo, tu llave como primer miembro, cifrado que el servidor no lee y las personas del grupo sí, y el consentimiento;
  4. "Frase del grupo" dos veces ("Quien la tenga leerá todo el grupo: dásela a cada miembro por un canal seguro").

  Botón: "Crear grupo". Un grupo en el que ya estás no se vuelve a crear. El diálogo enseña la orden como root y su confirmación de peligro y, después, el consentimiento (`team_share`, "Entiendo el riesgo"). Éxito: "Grupo acme creado", con dar la frase, añadir a cada miembro con su llave pública y compartir conversaciones.
- **"Unirme a un grupo"**: "El grupo" (nombre y tu nombre), "Dónde está el grupo" (el equipo del servidor, sin usuario: copysse entra como `copysse-<grupo>`; no aparece si ya está registrado), "Antes, tu llave" (pasar al administrador el archivo `.pub`, nunca el otro) y "Frase del grupo" (una vez; ya unido, puede ir vacía). Botón: "Unirme al grupo". Éxito: "Ya estás en el grupo acme", con traer lo de los demás (como rama) y compartir.

## Pasar el trabajo al servidor

El agente sigue una conversación en tu servidor, en tmux, mientras este equipo descansa (docs/SERVIDOR.md §5, §8 y §17). Una sola pantalla con apartados numerados y panel lateral; la cuenta elige la herramienta (`useAccountChoice("handoff")`: Claude Code y Codex, nunca las experimentales).

1. **"Proyecto":** la cuenta de este equipo y las carpetas recientes de sus conversaciones (la más reciente marcada), con cuántas tiene cada una, y "Elegir otra carpeta…". Cambiar de cuenta vuelve a empezar por aquí.
2. **"Conversación":** las del proyecto (también de sus subcarpetas), la más reciente marcada. La que está **abierta ahora** sale desactivada con "Abierta ahora" y "Ciérrala cuando termine su respuesta y vuelve aquí".
3. **"Servidor":** el tuyo (con varios, un desplegable). Sin servidor, un aviso con "Preparar mi servidor". Si el usuario no consta como dedicado (`sharedUser`), un aviso ("El agente podrá leer todo lo de este usuario (llaves, otros proyectos)") con cómo crear uno dedicado; el resumen lateral lo repite y antes de pasar se pregunta como confirmación **normal**. Que pueda hacerse root sale aparte, en rojo, en "Comprobación".
4. **"Qué se lleva de tu código":** "Tu código con git" (recomendado; con cuántos cambios sin guardar, sin tocar tu rama ni tu índice) o "El árbol entero" (para carpetas sin git; si no hay git, es la única).
5. **"Tu cuenta allí":** "Automático" (recomendado; dice lo que decidió: nada si allí hay sesión o tu llave), "Llevar mi llave de acceso" (desactivada si no hay llave guardada, con dónde crearla) e "Iniciaré sesión yo allí". En "Opciones avanzadas", la cuenta del servidor. "Copiar mi sesión" no se ofrece: dejaría la sesión entera en el servidor.
6. **"Archivos extra":** "No se llevan: .env, .env.local", cada uno con su botón para añadirlo, y "Elegir otro archivo…" (dentro del proyecto). Los añadidos salen en rojo con "Quitar": se confirman aparte, como peligro.
7. **"Comprobación":** se hace sola con lo elegido (`HandoffPreview`), con los componentes de Diagnóstico. Si copysse falta allí o es antiguo, **"Subir copysse"** sube el que va junto a la app (con su confirmación); "Corregir permisos" como en Mi servidor. Si el proyecto ya está en el servidor, "Reemplazar el trabajo que hay allí". "Volver a comprobar".

Botón: "Pasar el trabajo al servidor", activo solo si nada falla; la barra dice qué falta ("Al servidor le falta algo: mira «Comprobación».", "Antes verás lo que se lleva y lo confirmarás."). El diálogo enseña el plan y las confirmaciones: la normal y, de peligro, los archivos con secretos y reemplazar. Éxito: **"El trabajo sigue en vps"**, con el comando para ver el agente, "Copiar comando para ver el agente" y los pasos: verlo en una terminal (o en SSHorus), no abrir la conversación aquí y "Inicio → En el servidor → Traer de vuelta".

**Traer de vuelta** (desde la tarjeta de Inicio): una pantalla con "Lo que va a pasar" ("Se traen 5 cambios y la conversación «…». Lo que cambiaste aquí se conserva; si los dos tocasteis lo mismo, lo marcamos en el archivo para que elijas"), "El agente" (si sigue trabajando, "Cerrar el agente si sigue trabajando" es obligatorio, con el comando para verlo y cerrarlo tú) y "Qué queda en el servidor" ("Dejar la carpeta de trabajo en el servidor" y, si viajó la llave, "Dejar mi llave de acceso en la cuenta del servidor"). Botón: "Traer de vuelta"; después, el plan y la confirmación.
- Sin conflictos: "El trabajo ya está aquí", cuántos archivos y adónde, sin commit, con revisarlos, qué pasó con la conversación y si el servidor quedó limpio.
- **Con conflictos:** "El trabajo ya está aquí, con 2 archivos que revisar": qué pasó en llano (los dos cambiasteis lo mismo y copysse no elige por ti), la lista de archivos con la carpeta del proyecto ("Copiar la carpeta del proyecto"), "Cómo seguir" (con git, las marcas `<<<<<<<`, `=======` y `>>>>>>>`, arriba lo tuyo y abajo lo del servidor; con el árbol entero, el `<archivo>.servidor` al lado) y, plegado, "Nada se ha perdido": el respaldo `antes-de-volver` y la rama `copysse/vuelta-ID`.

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
