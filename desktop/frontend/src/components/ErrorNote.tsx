/** Error en lenguaje llano (mensaje ya saneado del backend) con "Qué hacer". */
export function ErrorNote({ message, todo }: { message: string | undefined; todo?: string }) {
  if (!message) return null;
  return (
    <div className="error-note" role="alert">
      <p>{message}</p>
      {todo && <p className="todo"><strong>Qué hacer:</strong> {todo}</p>}
    </div>
  );
}
