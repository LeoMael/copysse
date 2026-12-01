import { useState } from "react";
import { TextField } from "../../components/form/TextField";
import { Button } from "../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../components/ui/dialog";

interface Props {
  name: string;
  onSubmit: (name: string) => void;
  onClose: () => void;
}

/** Otro nombre para este equipo. Si no vale, lo dice el backend. */
export function DeviceNameDialog({ name, onSubmit, onClose }: Props) {
  const [value, setValue] = useState(name);
  const next = value.trim();
  const same = next === name || next === "";
  return (
    <Dialog open>
      <DialogContent title="Cambiar el nombre de este equipo" onEscape={onClose} description="Solo cambia cómo lo llama copysse: el nombre de red no se toca.">
        <form className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); if (!same) onSubmit(next); }}>
          <TextField label="Nombre" value={value} onChange={setValue} hint="De 1 a 64 letras, dígitos, espacios, «.», «_» o «-». Lo ya subido a tu servidor conserva el nombre de antes." />
          <DialogFooter>
            <Button onClick={onClose}>Cancelar</Button>
            <Button variant="primary" disabled={same} onClick={() => onSubmit(next)}>Cambiar el nombre</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
