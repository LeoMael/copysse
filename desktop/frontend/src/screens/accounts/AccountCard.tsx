import type { Account } from "../../bridge/types";

interface Props {
  account: Account;
  toolName: string;
  onUse: () => void;
  onSend: () => void;
  onRemove: () => void;
}


export function AccountCard({ account: a, toolName, onUse, onSend, onRemove }: Props) {
  const [label, cls] = a.loggedIn ? ["Sesión iniciada", "badge-ok"] : ["Sin iniciar", "badge-warn"];
  const count = a.sessions < 0 ? "¿? conversaciones" : a.sessions === 1 ? "1 conversación" : `${a.sessions} conversaciones`;
  return (
    <li className="account-card">
      <div className="account-head">
        <h3>{a.name}</h3>
        {a.main && <span className="badge badge-muted">principal</span>}
      </div>
      <p className="muted">{a.email || "Sin correo"} · {toolName}</p>
      <p>
        <span className={`badge ${cls}`}>{label}</span> <span className="muted">{count}</span>
      </p>
      {a.active && <p><span className="badge badge-accent">Se abre con <code>{a.command}</code></span></p>}
      <div className="actions actions-start">
        {!a.active && <button type="button" className="btn btn-small" onClick={onUse} aria-label={`Usar ${a.name} por defecto`}>Usar por defecto</button>}
        <button type="button" className="btn btn-small" onClick={onSend} aria-label={`Llevar ${a.name} a otro equipo`}>Llevar a otro equipo</button>
        <button type="button" className="btn btn-small" onClick={onRemove} aria-label={`Quitar ${a.name}`}>Quitar</button>
      </div>
      <details className="details">
        <summary>Detalles</summary>
        <p className="mono">Carpeta: {a.home}</p>
        <p className="mono">Comando: {a.command} · Inicio de sesión: {a.auth}</p>
      </details>
    </li>
  );
}
