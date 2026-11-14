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
