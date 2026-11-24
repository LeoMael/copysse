package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// ExtInstallResult dibuja el resultado de Extensions.Transfer o Import: qué
// se instaló, reemplazó, omitió o no se admite, los avisos de la escritura y
// qué hacer después (variables por definir, abrir una sesión nueva). Con
// err != nil explica qué quedó hecho (fallo a mitad) y dónde está el
// respaldo.
func ExtInstallResult(r *app.ExtTransferResult, err error) Lines {
	switch {
	case r == nil && err != nil:
		return Lines{ErrorLine(err)}
	case r == nil:
		return nil
	case err != nil:
		return append(partialInstall("La instalación de extensiones", r.Install), ErrorLine(err))
	case r.DryRun:
		return append(dryRunLines(r.Install), info("", "(--dry-run: no se escribió nada)")...)
	}
	return extDone(r)
}

// extDone es el resultado de una instalación que terminó bien.
func extDone(r *app.ExtTransferResult) Lines {
	var sum app.ExtInstallSummary
	if r.Preview != nil && r.Preview.Plan != nil {
		sum = r.Preview.Plan.Summary
	}
	counts, installed := extCounts(sum)
	out := info("")
	if installed == 0 {
		out = out.add(KindInfo, "No se instaló nada: "+counts+".")
	} else {
		out = out.add(KindOK, "Listo: "+counts+".")
	}
	out = append(out, installLines(r.Install)...)
	if r.Preview != nil {
		out = append(out, extFollowUp(r.Preview, installed)...)
	}
	return out
}

// extCounts resume las acciones del plan ("2 instaladas, 1 conservada…") y
// cuenta las que escriben algo.
func extCounts(s app.ExtInstallSummary) (string, int) {
	n := map[app.ExtInstallAction]int{}
	for _, it := range s.Items {
		n[it.Action]++
	}
	var parts []string
	if n[app.ExtInstall] > 0 {
		parts = append(parts, text.Pluralf(n[app.ExtInstall], "%d instalada", "%d instaladas"))
	}
	for _, c := range []struct {
		a         app.ExtInstallAction
		one, many string
	}{
		{app.ExtReplace, "%d reemplazada", "%d reemplazadas"},
		{app.ExtSame, "%d ya estaba igual", "%d ya estaban iguales"},
		{app.ExtKeep, "%d conservada (el destino ya tenía otra)", "%d conservadas (el destino ya tenía otras)"},
		{app.ExtUnsupported, "%d sin soporte en el destino", "%d sin soporte en el destino"},
	} {
		if n[c.a] > 0 {
			parts = append(parts, text.Pluralf(n[c.a], c.one, c.many))
		}
	}
	if len(parts) == 0 {
		parts = append(parts, "0 instaladas")
	}
	return strings.Join(parts, ", "), n[app.ExtInstall] + n[app.ExtReplace]
}

// extFollowUp dice qué queda por hacer tras instalar.
func extFollowUp(pv *app.ExtPreview, installed int) Lines {
	var out Lines
	if len(pv.SecretNames) > 0 && !pv.WithSecrets {
		out = out.add(KindWarn, "Define estas variables donde las uses (sus valores no se copiaron): "+sanJoin(pv.SecretNames))
	}
	if extHasShared(pv) {
		out = out.add(KindInfo, ExtSharedNote)
	}
	if installed > 0 {
		out = out.add(KindInfo, "Abre una sesión nueva de la herramienta para que cargue lo instalado.")
	}
	return out
}

// ExtExportResult dibuja el paquete de extensiones recién creado y cómo
// usarlo en el otro equipo.
func ExtExportResult(r *app.ExtExportResult) Lines {
	if r == nil || r.Bundle == nil {
		return nil
	}
	path := san(r.Bundle.Path)
	out := Lines{
		{KindOK, "Listo: " + path + " (" + text.HumanSize(r.Bundle.Size) + ", permisos 600)"},
		{KindInfo, "En el otro equipo: copysse ext import " + san(text.QuoteSh(baseName(r.Bundle.Path)))},
	}
	if pv := r.Preview; pv != nil {
		out = append(out, extExportNotes(pv)...)
	}
	return append(out, Warnings(r.Bundle.Warnings)...)
}

func extExportNotes(pv *app.ExtPreview) Lines {
	switch {
	case pv.Encrypted:
		return info(fmt.Sprintf("Los valores secretos (%s) van cifrados: al importar usa --with-secrets y la misma frase de paso.",
			sanJoin(pv.SecretNames)))
	case len(pv.SecretNames) > 0:
		return info("El paquete no lleva los valores de " + sanJoin(pv.SecretNames) +
			": define esas variables en el destino (o exporta con --with-secrets).")
	}
	return nil
}
