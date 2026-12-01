/** Qué hacer si no se pudo preparar el servidor (se muestra bajo el error, en el diálogo). */
export function SetupFailHint() {
  return (
    <ul>
      <li>Si dice que la huella del servidor no está en known_hosts: conéctate una vez desde una terminal con <code>ssh usuario@equipo</code>,
        compruébala y vuelve a intentarlo.</li>
      <li>Si ssh no pudo autenticarse: copysse entra con tu llave ssh o tu agente ssh, sin pedir contraseña. Con un usuario que ya tienes,
        puedes elegir la llave en «Opciones avanzadas».</li>
      <li>Si faltan órdenes en el servidor, la lista de arriba dice cuáles instalar allí.</li>
    </ul>
  );
}
