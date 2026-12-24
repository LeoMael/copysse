// Tipos y métodos de conectar un servidor (internal/desktop/dto_connect.go). La contraseña va como argumento suelto de Start* y la
// frase de la llave llega por op:input secreto: ninguna se guarda.

/** Una llave privada de ~/.ssh (nunca su contenido). */
export interface LocalKey {
  path: string;
  name: string;
  /** ed25519, rsa… ("" sin su .pub). */
  type: string;
  /** SHA256:… ("" sin su .pub). */
  fingerprint: string;
  /** La que creó copysse. */
  dedicated: boolean;
}

/** Un alias de ~/.ssh/config. */
export interface SSHHost {
  alias: string;
  user: string;
  host: string;
  port: number;
  identity: string[];
  proxyJump: string;
  /** false: ssh no supo decir a dónde lleva. */
  resolved: boolean;
  /** El servidor de copysse que ya lo usa ("" = ninguno). */
  registered: string;
}

export interface ServerConnectReq {
  /** Si ya está registrado, entra en él (y target puede ir vacío). */
  name: string;
  /** usuario@equipo o un alias de ~/.ssh/config. */
  target: string;
  /** 0 = el de ssh. */
  port: number;
  /** Ruta de la llave privada ("" = la del alias o la que elija ssh). */
  identity: string;
}

/** Conectar, elegir, desconectar y olvidar servidores (DESKTOP_BRIDGE.md, «Ampliación: conectar y workspaces»). */
export interface ConnectMethods {
  /** Las llaves privadas de ~/.ssh. */
  LocalSSHKeys(): Promise<LocalKey[]>;
  /** Los alias de ~/.ssh/config, sin conectar. */
  SSHHosts(): Promise<SSHHost[]>;
  /** El diálogo de elegir una llave, abierto en ~/.ssh ("" = cancelado). */
  PickSSHKey(): Promise<string>;
  /** Lo deja como el último usado, sin conectar. */
  SelectServer(name: string): Promise<void>;
  /** Cierra la conexión abierta. */
  ServerDisconnect(name: string): Promise<void>;
  /** Lo registra si es nuevo y entra. Una huella nueva se confirma (de peligro). password "" = sin contraseña. */
  StartServerConnect(req: ServerConnectReq, password: string): Promise<string>;
  /** «No volver a pedir la contraseña»: pone una llave de este equipo en el servidor y comprueba que se entra con ella. */
  StartServerInstallKey(server: string, password: string): Promise<string>;
  /** Lo quita de este equipo sin tocar el servidor: op:choose forget_keys y op:confirm normal. */
  StartServerForget(name: string): Promise<string>;
}
