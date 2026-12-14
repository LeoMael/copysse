# copysse 0.4.1

**Cuánto te queda en cada cuenta**, y ahora también **lo real**, preguntado al servidor de cada herramienta. Detalle técnico: `docs/DESKTOP_BRIDGE.md`, «Ampliación: límites de uso de cada cuenta», y `docs/SERVIDOR.md` §18.5.

**Nada está firmado.** Windows dirá «editor desconocido» y, en macOS, la primera vez hay que abrir con clic derecho → Abrir. Las versiones de Windows y macOS no se han probado en equipos reales. Comprueba `SHA256SUMS`.

## Lo nuevo

- **«Lo que te queda»** en Inicio, y una barra por límite en cada cuenta de Gestión → Cuentas: lo que queda de las 5 horas y de la semana (y, si los hay, de Opus o Sonnet), en verde, ámbar o rojo, y cuándo se renueva. Gestión abre ahora en Cuentas.
- **Consultar lo real.** Lo que Claude Code y Codex apuntan en disco solo se pone al día cuando usas esa cuenta, así que podía decir «queda todo» con la cuota ya gastada. Cada cuenta tiene **«Consultar ahora»**, e Inicio, **«Consultar todas»**: se pregunta al servidor, sin gastar turnos ni tokens. Si falla, se sigue viendo lo apuntado, con el motivo al lado.
  - **Claude Code:** lo mismo que pide `/usage`, con la sesión de la cuenta. **copysse nunca renueva la sesión**: si caducó, te dirá que abras `claude` en esa cuenta y vuelvas a consultar (renovarla aquí dejaría fuera a Claude Code y al otro equipo, si copiaste la sesión).
  - **Codex:** con `codex app-server`, el servidor oficial de sus extensiones. Con clave de API no hay límites que consultar.
  - **Antigravity**, que no lo apunta: con `agy -p "/usage"` (1.5.21 o posterior) en una carpeta temporal que se borra, sin dejar nada en la cuenta.
- **Ajustes → «Consultar lo real»:** al pulsar (por defecto) o automático, al abrir Inicio o Cuentas y como mucho cada 5 minutos.
- OpenCode no lo apunta ni se le puede preguntar: no sale.

En la CLI: **`copysse account usage [-t HERRAMIENTA] [--live] [--json]`**. `--live` pregunta lo real a Claude Code, Codex y Antigravity.

## Cambios que afectan a scripts

Frente a la 0.4.0, solo añadidos:
- **`account usage`**, nueva. `--json`: `{accounts:[{tool, name, number?, main, command, state, live, can_probe, read_at?, plan?, windows:[{kind, scope?, minutes?, used_percent, left_percent, resets_at?, renewed}], error?}]}`, con `state` = `ok`, `no_data`, `unsupported`, `live` o `error`.
- La consulta en vivo de Claude Code usa una dirección sin documentar de Anthropic (la misma que Claude Code): si cambia, es un error, nunca un dato falso.
