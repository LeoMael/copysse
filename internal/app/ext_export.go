package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// Export guarda extensiones en un paquete .copysse (manifest.kind =
// "extensions"). Muestra el plan a c (si es Reviewer) y confirma antes de
// escribir. Sin WithSecrets los secretos no entran y quedan como ${NOMBRE};
// con él los valores van cifrados en el paquete con SecretVault (que pide la
// frase de paso) y se confirma antes. Las extensiones de proyecto se pueden
// exportar (no se pasan entre cuentas).
func (e *Extensions) Export(ctx context.Context, req ExtExportRequest, c Confirmer) (res *ExtExportResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	src, err := e.readSource(ctx, req.From, req.Select, true)
	if err != nil {
		return nil, err
	}
	plain, omitted, err := e.dropSecretFiles(ctx, src, req)
	if err != nil {
		return nil, err
	}
	names := secretNamesByIndex(src.payloads)
	all, values := prepareSecrets(src.payloads, req.WithSecrets)
	pv := e.exportPreview(src, req, all, values)
	pv.PlainSecrets, pv.WithSecrets, pv.Omitted = plain, values || len(plain) > 0, omitted
	if err := e.checkExtOutput(ctx, pv); err != nil {
		return nil, err
	}
	asks := []domain.Confirmation{{ID: domain.ConfirmCreate, Text: fmt.Sprintf("¿Crear %s?", pv.Output)}}
	if ask, ok := exportSecretsAsk(values, plain); ok {
		asks = append([]domain.Confirmation{ask}, asks...)
	}
	pv.Confirmations = asks
	if err := gateAsk(ctx, c, pv, asks...); err != nil {
		return nil, err
	}
	return e.writeExtBundle(ctx, pv, src, names)
}

func (e *Extensions) exportPreview(src *extSource, req ExtExportRequest, names []string, values bool) *ExtPreview {
	out := req.Output
	if out == "" {
		out = DefaultExtBundleName(src.acc.Tool, e.now())
	}
	ws := append(append(pluginWarnings(src.items), src.warnings...), secretWarning(names, values, true)...)
	if req.WithSecrets && !values {
		ws = append(ws, domain.Warning{Code: domain.WarnNotIncluded,
			Text: "pediste --with-secrets, pero estas extensiones no llevan valores que cifrar: el paquete no se cifra"})
	}
	return &ExtPreview{Action: ExtActionExport, From: &ExtEnd{Tool: src.acc.Tool, Account: src.acc}, Items: src.items,
		Warnings: ws, Code: e.hintLines(src.payloads), SecretNames: names, WithSecrets: values, Encrypted: values, Output: out}
}

// checkExtOutput comprueba que la salida no exista: el paquete nunca pisa
// nada, así que termina con un error (que dice lo que pasa una sola vez) sin
// mostrar el plan ni preguntar.
func (e *Extensions) checkExtOutput(ctx context.Context, pv *ExtPreview) error {
	exists, err := e.d.Output.Exists(ctx, pv.Output)
	if err != nil {
		return fmt.Errorf("comprobar %s: %w", pv.Output, err)
	}
	if exists {
		return fmt.Errorf("%s ya existe: no lo piso (elige otro nombre con -o)", pv.Output)
	}
	return nil
}

// writeExtBundle cifra los secretos (si los hay), arma las entradas y
// escribe el paquete; la carpeta temporal del secreto se borra siempre.
func (e *Extensions) writeExtBundle(ctx context.Context, pv *ExtPreview, src *extSource, names map[int][]string) (res *ExtExportResult, err error) {
	entries, err := encodeExtensions(src.payloads, names)
	if err != nil {
		return nil, err
	}
	if pv.Encrypted {
		dir, cleanup, serr := e.d.Scratch()
		if serr != nil {
			return nil, fmt.Errorf("crear la carpeta temporal para los secretos: %w", serr)
		}
		defer func() {
			if cerr := cleanup(); cerr != nil {
				err = errors.Join(err, fmt.Errorf("borrar la carpeta temporal de los secretos: %w", cerr))
			}
		}()
		sealed, serr := e.sealSecrets(ctx, dir, src.acc, secretSet(src.payloads))
		if serr != nil {
			return nil, serr
		}
		entries = append(entries, ExportEntry{Src: sealed, Dst: extSecretsName})
	}
	version, _ := src.tool.Detect(ctx)
	info, err := e.d.Bundles.Write(ctx, pv.Output, extManifest(src.acc.Tool, version, e.now()), entries)
	if err != nil {
		return nil, fmt.Errorf("escribir el paquete %s: %w", pv.Output, err)
	}
	return &ExtExportResult{Preview: pv, Bundle: info}, nil
}

func extManifest(tool domain.ToolID, version string, now time.Time) Manifest {
	return Manifest{Kind: BundleKindExtensions, CreatedAt: now.UTC().Truncate(time.Second), Tool: tool, ToolVersion: version}
}
