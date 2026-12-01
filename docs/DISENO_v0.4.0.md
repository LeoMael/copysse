# Diseño v0.4.0 y v0.5.0: ver, gestionar, llevar y traer en un solo sitio

Estado: **aprobado por el usuario el 2026-11-30**, con la frase de las cuentas encendida por defecto. La 0.4.0 está hecha (2026-12-01); lo que cambió respecto al diseño, en [AUDITORIA_v0.4.0.md](AUDITORIA_v0.4.0.md) y [SERVIDOR.md](SERVIDOR.md) §19. Maqueta: [diseno-v0.4.0.html](diseno-v0.4.0.html).

## 1. Lo que pidió el usuario

1. Ver y gestionar las conversaciones de este PC: ver sus datos, **leer el chat**, borrar y un botón de enviar.
2. Lo mismo con las **skills** de Claude, Codex y Gemini (Antigravity).
3. Lo mismo en el servidor, con lo que solo hay allí (sesiones activas, estado, si copysse está instalado), y poder bajarlo en otro PC o **usarlo en el mismo servidor**.
4. Quitar lo redundante: «Importar archivo» ya está en Inicio; traer cuenta y traer conversaciones pueden ser una; en «Llevar conversaciones», añadir skills.
5. Para llevar al servidor, ya conectado, la frase no es necesaria o es opcional.

## 2. Menú: de 14 a 6

| Menú | Qué junta |
|---|---|
| **Inicio** | Lo que pide atención, lo que trabaja en el servidor, seguir lo último y soltar un archivo (el único «Importar archivo») |
| **Gestión** | Pestañas *Conversaciones*, *Skills* y *Cuentas* de este equipo (sustituye a Mis cuentas) |
| **Llevar** | Llevar mi cuenta + Llevar conversaciones + **skills**: se marca qué y a dónde (mi servidor, archivo, otro equipo por SSH) |
| **Traer** | Traer mi cuenta + Traer conversaciones + skills: del servidor o de un archivo; copysse reconoce qué es |
| **Servidor** | Mi servidor + En tu servidor + Conversaciones en tu servidor + Grupo + Pasar el trabajo. Mismas pestañas que Gestión, y además *Sesiones*, *Estado* y *Grupos* |
| **Este equipo** | Diagnóstico + Preparar este equipo |

«Enviar» en cualquier fila abre Llevar con eso ya elegido. No se pierde ninguna función: una prueba recorre las acciones de hoy y comprueba que cada una sigue accesible.

## 3. Gestión → Conversaciones

Fila: título, herramienta y cuenta, proyecto, último uso, tamaño total, mensajes y estado (abierta ahora · trabajando en el servidor · al día · solo aquí · cambió aquí / allí · se separaron). Búsqueda, filtros (cuenta, proyecto, estado, antigüedad), selección múltiple y espacio total.

**Acciones:** Ver · Continuar · Enviar · Pasar al servidor · Borrar.

**Ver:** los datos y **el chat**, de solo lectura, por páginas. Texto saneado y nunca como HTML; las salidas de herramientas van plegadas. Claude y Codex; las demás, lo que su adaptador permita, y si no, se dice.

**Borrar** va a una papelera recuperable. Se rechaza si está abierta o traspasada. La memoria del proyecto no se toca.

```
copysse session list [--all] [--open] [--sort used|size|created] [--older-than 90d] [--json]
copysse session info ID [--json]
copysse session show ID [--from N] [--limit N] [--json]        # leer el chat
copysse session rm ID... | prune --older-than DUR  [--dry-run] [-y] [--json]
copysse session trash list | restore ID | empty [--older-than DUR]
```

## 4. Gestión → Skills

El motor (`copysse ext`) ya lista, compara, copia, exporta e importa skills, commands, agents y reglas de Claude, Codex y agy; falta la app y: ver, borrar, favoritas y servidor. OpenCode no está soportado. agy las comparte entre todas sus cuentas.

Fila: nombre, descripción, tipo, herramienta y cuenta, tamaño, si ejecuta código, si lleva secretos y en qué otras cuentas está (igual / distinta / falta).

**Acciones:** Ver (archivos y contenido de SKILL.md) · Copiar a otra cuenta o herramienta · Enviar · Favorita · Borrar (papelera).

Solo se borra lo tuyo: no las de plugins, de la nube, del producto ni las de un proyecto. Instalar una skill **que ejecuta código** pide confirmación. Los secretos no viajan sin `--with-secrets`. En esta versión, solo el espacio personal: en un grupo serían código de otra persona.

```
copysse ext list … --json      (hoy «ext list» no tiene --json; se añade a todas las de ext)
copysse ext show REF [--json] · copysse ext rm REF... [--dry-run] [-y] [--json] · copysse ext fav add|rm|ls
copysse ext push [REF...|--fav] · copysse ext pull [REF...|--fav] [--to HERR[:CUENTA]] [--list]
```

## 5. Servidor

- **Conversaciones, Skills, Cuentas:** lo subido, con las acciones de Gestión: Ver (se baja y se descifra; una skill pasa un momento por una carpeta temporal 0700 que se borra siempre), Bajar aquí, Borrar y «Usar en el servidor» (§8).
- **Sesiones:** lo que trabaja allí. Se pregunta al copysse del servidor (`session list --open --json` por ssh). Los traspasos, desde cualquier PC; y los `claude`/`codex` abiertos sin copysse por **ese mismo usuario**. Entrar, parar (los que no son de copysse, con confirmación de peligro), traer y borrar.
- **Estado:** usuario (dedicado, sudo), copysse (versión de allí frente a la de aquí, Instalar / Actualizar), claude, codex, tmux, git y espacio. Hoy `server check` da por bueno un copysse antiguo: pasará a avisar.
- **Grupos:** los de hoy.

```
copysse server sessions [--server S] [--json] · copysse server session attach|stop|rm ID [--accept …]
copysse server account ls|rm ID · copysse server show (añade skills y cuentas) · server check (versión y usuario)
```

## 6. Sin frase al llevar al servidor

| Qué | Hoy | v0.4.0 |
|---|---|---|
| Conversaciones y skills, ya conectado | Sin frase (la llave está en este equipo) | Igual |
| **Cuenta** | Frase de entrega obligatoria, al subir y al bajar | **Opcional, encendida por defecto.** Si se apaga (`--no-delivery-passphrase`), va cifrada solo con la llave de tu espacio; sigue caducando, siendo de un solo uso y pidiendo la confirmación de peligro, que dice lo que se pierde |
| **Primera conexión de otro PC** | Frase del espacio | Frase, **o un código de emparejamiento** de un solo uso (10 min) que da un PC ya conectado |
| **Crear el espacio** | Frase obligatoria | Frase **o código de recuperación** generado, que se guarda una vez |
| Grupos y archivos `.copysse` con cuenta | Frase | **Sigue obligatoria**: ahí no hay un equipo tuyo ya conectado que guarde la llave |

Lo que cambia en seguridad: sin frase de entrega, quien entre en **uno de tus equipos conectados** (o robe su llave del espacio) y tenga acceso al servidor puede abrir la cuenta subida mientras no caduque. El servidor solo sigue sin poder abrirla. Nunca se deja la llave sin cifrar en el servidor. Esto cambia la decisión 2 de `SERVIDOR.md` §13 (doble cifrado), que pasa a ser opcional.

El código de emparejamiento es la parte delicada (va por el servidor, que se considera hostil): diseño con intercambio autenticado por contraseña (PAKE) y revisión propia. Si no llega a tiempo, sale en la 0.5.0 y la frase sigue.

## 7. Nombre de equipo fijo

Hoy es el nombre de red del momento: el mismo PC aparece como `fedora` y como `DA-B6-C7-8E-B2-08`. Se guarda un nombre y un id la primera vez; los anteriores quedan como alias, apuntados aquí y nunca tomados de lo que diga el servidor.

## 8. v0.5.0: usar en el mismo servidor

- **Conversación:** arranca allí, en tmux, una ya subida (`copysse server run ID`). Este PC la baja, la descifra y la entrega por ssh; el servidor sigue sin la llave del almacén. Mientras trabaja está en claro allí: se confirma, y al terminar se guarda y se limpia.
- **Cuenta:** inicio de sesión **propio del servidor** con un enlace (recomendado) o la llave de acceso (peligro). Las credenciales del PC no se copian: dos equipos con la misma sesión se la cierran.
- **Skills:** instalarlas en el usuario del servidor (ejecutan código allí: confirmación).

## 9. Orden

| Bloque | Contenido |
|---|---|
| 0.4.0 A | Motor y CLI: gestión de conversaciones, papelera y leer el chat |
| 0.4.0 B | Motor y CLI: skills (ver, borrar, favoritas, push/pull) |
| 0.4.0 C | Motor y CLI: sesiones y estado del servidor, cuentas subidas, frase opcional, nombre de equipo |
| 0.4.0 D | App: el menú nuevo, con A-C |
| 0.4.0 E | Revisión de seguridad, CI a mano en los tres sistemas, etiqueta, release e instalación |
| 0.5.0 | Usar en el servidor; emparejamiento si no entró; fase 4 con SSHorus |

## 10. Decisiones del usuario (2026-11-30)

1. Menú de 6. «Enviar» = a mi servidor, a un archivo, a otro equipo o (una skill) a otra cuenta. No es escribir mensajes al chat.
2. Frase de entrega de las cuentas: opcional y **encendida por defecto**.
3. Papelera de 30 días.
4. En el servidor, inicio de sesión propio (v0.5.0).
5. Se ven también los `claude`/`codex` abiertos sin copysse; pararlos es confirmación de peligro.
6. El emparejamiento por código pasa a la 0.5.0: en la 0.4.0 sigue la frase del espacio.
