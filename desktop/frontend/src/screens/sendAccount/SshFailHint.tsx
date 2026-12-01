/** Por qué falla casi siempre el envío por SSH, en llano, y cómo volver al archivo cifrado. */
export function SshFailHint() {
  return (
    <>
      <p><strong>No se pudo enviar por SSH.</strong> Lo más probable:</p>
      <ul>
        <li>El otro equipo pide contraseña: esta app solo puede entrar con una clave SSH o un agente SSH.</li>
        <li>copysse no está instalado en el otro equipo.</li>
      </ul>
      <p>Arréglalo o elige «Archivo» en «A dónde» para llevarla en un archivo cifrado.</p>
    </>
  );
}
