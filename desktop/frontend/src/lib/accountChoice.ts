// Elegir una cuenta de cualquier herramienta: la herramienta se deduce de la cuenta elegida.
// Lógica pura (sin React): agrupar, elegir la de por defecto y codificar la elección para un desplegable.
import type { Account, Caps, Tool } from "../bridge/types";
import { accountLabel, accountNameText, accountParts, accountStatus } from "./accounts";
import { usable } from "./tools";

/** Una cuenta concreta. `account = ""` es la principal (contrato del puente). */
export interface AccountRef {
  tool: string;
  account: string;
}

export interface AccountOption {
  ref: AccountRef;
  /** Cómo se llama para el usuario, en texto: el comando y el correo, y «(principal)». */
  label: string;
  /** El estado en pocas palabras ("Sesión iniciada"); "" si no se sabe. */
  hint: string;
  /** La cuenta del backend; no la hay si la herramienta no enumera cuentas (solo su principal). */
  account?: Account;
}

export interface AccountGroup {
  tool: Tool;
  options: AccountOption[];
}

/** Se añade «(principal)» a la principal, salvo si su nombre ya lo dice («cuenta principal»). */
export function saysMain(a: Pick<Account, "email" | "command" | "name" | "main">): boolean {
  return a.main && accountParts(a).detail !== accountNameText("");
}

function optionOf(a: Account): AccountOption {
  return { ref: { tool: a.tool, account: a.name }, label: `${accountLabel(a)}${saysMain(a) ? " (principal)" : ""}`, hint: accountStatus(a).label, account: a };
}

/** La herramienta no enumera cuentas: se ofrece su principal, que el backend resuelve con "". */
function mainOnly(t: Tool): AccountOption {
  return { ref: { tool: t.id, account: "" }, label: "Cuenta principal", hint: "" };
}

/**
 * Las cuentas de cada herramienta detectada que puede hacer `cap`, en el orden del backend y con la
 * principal primero. Las herramientas no detectadas (o sin la capacidad) no aparecen.
 */
export function groupAccounts(tools: Tool[], accounts: Account[], cap: keyof Caps): AccountGroup[] {
  return tools.filter((t) => usable(t, cap)).map((tool) => {
    const mine = accounts.filter((a) => a.tool === tool.id).sort((a, b) => Number(b.main) - Number(a.main));
    return { tool, options: mine.length > 0 ? mine.map(optionOf) : [mainOnly(tool)] };
  });
}

export function sameRef(a: AccountRef | null | undefined, b: AccountRef | null | undefined): boolean {
  return !!a && !!b && a.tool === b.tool && a.account === b.account;
}

export function findOption(groups: AccountGroup[], ref: AccountRef | null): AccountOption | undefined {
  return groups.flatMap((g) => g.options).find((o) => sameRef(o.ref, ref));
}

/**
 * La cuenta que vale: la pedida si existe; si no, la principal de su herramienta; si tampoco, la
 * principal de la primera herramienta. null si no hay ninguna herramienta que sirva.
 */
export function resolveChoice(groups: AccountGroup[], want: Partial<AccountRef> = {}): AccountRef | null {
  const exact = want.tool !== undefined && want.account ? findOption(groups, { tool: want.tool, account: want.account }) : undefined;
  if (exact) return exact.ref;
  const group = groups.find((g) => g.tool.id === want.tool) ?? groups[0];
  return group?.options[0]?.ref ?? null;
}

// Radix Select necesita un valor de texto no vacío: "<herramienta>/<cuenta>" (los ids no llevan "/").
export function refKey(ref: AccountRef): string {
  return `${ref.tool}/${ref.account}`;
}

export function parseRefKey(key: string): AccountRef {
  const i = key.indexOf("/");
  return i < 0 ? { tool: key, account: "" } : { tool: key.slice(0, i), account: key.slice(i + 1) };
}
