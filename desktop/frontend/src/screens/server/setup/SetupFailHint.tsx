/** Qué hacer si no se pudo preparar el servidor (se muestra bajo el error, en el diálogo). */
export function SetupFailHint() {
  return (
    <ul>
      <li>Si ssh no pudo autenticarse: tu administrador tiene que entrar con tu llave ssh o tu agente ssh. Si solo entra con contraseña, usa
        «Conectar un servidor».</li>
      <li>Si dice que la huella del servidor no está en known_hosts: conéctate una vez desde una terminal con <code>ssh usuario@equipo</code>,
        compárala con la de tu proveedor y vuelve a intentarlo.</li>
      <li>Si faltan órdenes en el servidor, la lista de arriba dice cuáles instalar allí.</li>
    </ul>
  );
}
