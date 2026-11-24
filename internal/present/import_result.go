package present

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/text"
)

// ImportResult dibuja el resultado de ImportSessions (las líneas para
// reanudar, para el shell sh). Con err != nil explica qué quedó hecho (fallo
// a mitad) y dónde está el respaldo.
func ImportResult(r *app.ImportResult, sh domain.Shell, err error) Lines {
	if r == nil {
		if err != nil {
			return Lines{ErrorLine(err)}
		}
		return nil
	}
	if err != nil {
		return append(ImportFailure(r), ErrorLine(err))
	}
	if r.DryRun {
		return append(dryRunLines(r.Install), info("", "(--dry-run: no se escribió nada)")...)
	}
	out := info("").add(KindOK, "Importado.")
	out = append(out, installLines(r.Install)...)
	out = append(out, nativeLines(r.Native)...)
	if r.Preview != nil {
		out = append(out, ResumeHints(r.Resume, r.Preview.Account, sh)...)
	}
	return out.add(KindInfo, "").add(KindWarn, "Si copiaste el paquete a un USB, bórralo de ahí.")
}

// ImportFailure explica qué quedó hecho cuando la importación falla (sin el
// mensaje de error, que quien llama muestra aparte).
func ImportFailure(r *app.ImportResult) Lines {
	if r == nil {
		return nil
	}
	if r.Preview != nil && r.Preview.Native != nil {
		return info("").add(KindError, "La importación con la herramienta falló; revisa su estado.")
	}
	return partialImport(r.Install)
}

func installLines(res *fsplan.Result) Lines {
	if res == nil {
		return nil
	}
	var out Lines
	if res.Stats.Changed > 0 {
		out = out.add(KindInfo, text.Pluralf(res.Stats.Changed, "  rutas reescritas en %d línea", "  rutas reescritas en %d líneas"))
	}
	if res.Stats.Invalid > 0 {
		out = out.add(KindWarn, text.Pluralf(res.Stats.Invalid, "  ! %d línea no era JSON válido: se copió tal cual, sin reescribir",
			"  ! %d líneas no eran JSON válido: se copiaron tal cual, sin reescribir"))
	}
	if len(res.Conflicts) > 0 {
		out = out.add(KindWarn, "  NO copiado porque ya existe distinto: "+sanJoin(res.Conflicts))
	}
	for _, w := range res.Warnings {
		out = out.add(KindWarn, "  ! "+san(w))
	}
	if res.BackupDir != "" && (len(res.MovedToBackup) > 0 || len(res.CopiedToBackup) > 0) {
		out = out.add(KindInfo, "  respaldo de lo reemplazado: "+san(res.BackupDir))
	}
	return out
}

// nativeLines dibuja el resultado de una importación nativa.
func nativeLines(r *app.NativeImportResult) Lines {
	if r == nil {
		return nil
	}
	var out Lines
	for _, w := range r.Written {
		out = out.add(KindInfo, "  + "+san(w))
	}
	if r.BackupDir != "" {
		out = out.add(KindInfo, "  respaldo de lo reemplazado: "+san(r.BackupDir))
	}
	return append(out, Warnings(r.Warnings)...)
}

func dryRunLines(res *fsplan.Result) Lines {
	if res == nil {
		return nil
	}
	out := info("", text.Pluralf(len(res.Written), "Se escribiría %d destino.", "Se escribirían %d destinos."))
	for _, w := range res.Written {
		out = out.add(KindInfo, "  + "+san(w))
	}
	if len(res.MovedToBackup) > 0 {
		out = out.add(KindInfo, "  se moverían al respaldo: "+sanJoin(res.MovedToBackup))
	}
	if len(res.Conflicts) > 0 {
		out = out.add(KindWarn, "  conflictos: "+sanJoin(res.Conflicts))
	}
	return out
}

// partialImport cuenta qué quedó hecho cuando la instalación falla a mitad.
func partialImport(res *fsplan.Result) Lines { return partialInstall("La importación", res) }

// partialInstall es partialImport para cualquier operación (what es su
// nombre: "La importación", "La instalación de extensiones").
func partialInstall(what string, res *fsplan.Result) Lines {
	if res == nil {
		return info("").add(KindError, what+" falló antes de escribir nada.")
	}
	head := what + " falló a mitad."
	if res.RolledBack {
		head = what + " falló y se deshizo."
	}
	out := info("").add(KindError, head)
	written := map[string]bool{}
	for _, w := range res.Written {
		written[w] = true
		out = out.add(KindInfo, "  ya instalado: "+san(w))
	}
	for _, mv := range res.MovedToBackup {
		if !written[mv] {
			out = out.add(KindDanger, "  movido al respaldo y NO reemplazado (restáuralo desde el respaldo): "+san(mv))
		}
	}
	switch {
	case res.BackupDir != "":
		out = out.add(KindInfo, "  respaldo: "+san(res.BackupDir))
	case len(res.Written) == 0:
		out = out.add(KindInfo, "  no se cambió nada")
	}
	return out
}

func sanJoin(ss []string) string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = san(s)
	}
	return strings.Join(out, ", ")
}
