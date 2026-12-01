import { ArrowUpFromLine, FileArchive, MonitorUp, Server } from "lucide-react";
import { Button, type ButtonProps } from "../../../components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "../../../components/ui/dropdown-menu";

interface Props extends Pick<ButtonProps, "size" | "variant"> {
  /** Qué se envía, para el lector de pantalla («Enviar «Migrar…»»). */
  label: string;
  text?: string;
  /** Sin ellas, ese destino sale desactivado (handoff: no sale). */
  onServer?: () => void;
  onFile?: () => void;
  onHandoff?: () => void;
  disabled?: boolean;
}

/** «Enviar ▾»: a tu servidor, a un archivo o pasarle el trabajo al servidor. Cada cosa abre su pantalla con esto ya elegido. */
export function SendMenu({ label, text = "Enviar", onServer, onFile, onHandoff, disabled, size = "sm", variant }: Props) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button size={size} variant={variant} aria-label={label} disabled={disabled || (!onServer && !onFile && !onHandoff)}>
          <ArrowUpFromLine aria-hidden="true" /> <span className={size === "sm" ? "max-sm:sr-only" : undefined}>{text}</span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        <DropdownMenuItem disabled={!onServer} onSelect={onServer}><Server aria-hidden="true" />A mi servidor…</DropdownMenuItem>
        <DropdownMenuItem disabled={!onFile} onSelect={onFile}><FileArchive aria-hidden="true" />A un archivo…</DropdownMenuItem>
        {onHandoff && <DropdownMenuItem onSelect={onHandoff}><MonitorUp aria-hidden="true" />Pasar el trabajo al servidor…</DropdownMenuItem>}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
