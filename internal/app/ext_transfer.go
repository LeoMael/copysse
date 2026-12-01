package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Transfer pasa extensiones de una cuenta a otra con un solo flujo, sea la
// misma herramienta (claude → claude2) o no (claude → codex): lee con el
// ExtensionReader del origen, planifica con el ExtensionWriter del destino,
// muestra el plan a c (si es Reviewer), pide las confirmaciones (también la
// de ejecutar código) e instala con Installer. Con DryRun muestra el plan y
// simula sin escribir. Una vez aceptada la última pregunta, la instalación
// no se interrumpe aunque se cancele ctx (context.WithoutCancel).
func (e *Extensions) Transfer(ctx context.Context, req ExtTransferRequest, c Confirmer) (*ExtTransferResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if req.To.Tool == "" {
		req.To.Tool = req.From.Tool
	}
	w, dst, err := e.destination(ctx, req.From, req.To)
	if err != nil {
		return nil, err
	}
	src, err := e.readSource(ctx, req.From, req.Select, false)
	if err != nil {
		return nil, err
	}
	shared, err := src.dropShared(ctx, dst)
	if err != nil {
		return nil, err
	}
	src.warnings = append(src.warnings, shared...)
	names, values := prepareSecrets(src.payloads, req.Install.WithSecrets)
	pv := &ExtPreview{Action: ExtActionTransfer, DryRun: req.DryRun, Items: src.items, SecretNames: names,
		WithSecrets: values, From: &ExtEnd{Tool: src.acc.Tool, Account: src.acc}, To: &ExtEnd{Tool: dst.Tool, Account: dst},
		Warnings: append(src.warnings, secretWarning(names, values, false)...)}
	return e.install(ctx, pv, w, src.payloads, req.Install, c, nil)
}

// destination resuelve la cuenta de destino y su ExtensionWriter, y
// comprueba que no sea la misma cuenta que el origen.
func (e *Extensions) destination(ctx context.Context, from, to Target) (ExtensionWriter, domain.Account, error) {
	w, dst, err := e.writerFor(ctx, to)
	if err != nil {
		return nil, domain.Account{}, err
	}
	src, err := e.resolve(ctx, from)
	if err != nil {
		return nil, domain.Account{}, err
	}
	if from.Tool == to.Tool && src.Name == dst.Name {
		return nil, domain.Account{}, fmt.Errorf("el origen y el destino son la misma cuenta (%s de %s): elige otra con --to", dst.Name, to.Tool)
	}
	return w, dst, nil
}

// writerFor resuelve la cuenta to y el ExtensionWriter de su herramienta.
func (e *Extensions) writerFor(ctx context.Context, to Target) (ExtensionWriter, domain.Account, error) {
	_, w, err := port[ExtensionWriter](e.d.Tools, to.Tool, "instalar extensiones")
	if err != nil {
		return nil, domain.Account{}, err
	}
	dst, err := e.resolve(ctx, to)
	if err != nil {
		return nil, domain.Account{}, err
	}
	dst.Tool = to.Tool
	return w, dst, nil
}

// secretReveal pone en las cargas los valores secretos que hasta entonces
// eran de relleno. Se llama después de confirmar y puede pedir la frase de
// paso.
type secretReveal func(ctx context.Context, ps []domain.ExtPayload) error

// install planifica en el destino, muestra el plan, confirma e instala. Lo
// comparten Transfer e Import: ps ya no lleva valores secretos si req no los
// pide. Con reveal, los valores reales se obtienen tras la confirmación y se
// vuelve a planificar con ellos antes de escribir.
func (e *Extensions) install(ctx context.Context, pv *ExtPreview, w ExtensionWriter, ps []domain.ExtPayload, req ExtInstallRequest, c Confirmer, reveal secretReveal) (*ExtTransferResult, error) {
	dst := pv.To.Account
	markCode(ps, pv.Items)
	plan, err := planInstall(ctx, w, dst, ps, req)
	if err != nil {
		return nil, err
	}
	pv.Plan = plan
	written := installedPayloads(plan, ps)
	pv.Code, pv.Plugins = e.hintLines(written), e.pluginLines(written)
	pv.Warnings = append(pv.Warnings, machineWarning(plan, dst.Tool)...)
	pv.Confirmations = installAsks(pv, ps, dst)
	switch {
	case pv.DryRun:
		return e.dryRun(ctx, pv, c)
	case len(plan.Install.Ops) == 0:
		// Nada que escribir (todo igual, conservado o sin soporte): se
		// muestra el plan y no se pregunta nada.
		if err := review(ctx, c, pv); err != nil {
			return nil, err
		}
		return &ExtTransferResult{Preview: pv}, nil
	}
	if err := gateAsk(ctx, c, pv, pv.Confirmations...); err != nil {
		return nil, err
	}
	if reveal != nil {
		if err := replanWithSecrets(ctx, pv, w, ps, req, reveal); err != nil {
			return nil, err
		}
	}
	return e.apply(ctx, pv)
}

// planInstall pide al destino el plan de instalar ps. Las que son plugins no
// llegan a él sin AllowPlugin: salen en el resumen como no admitidas.
func planInstall(ctx context.Context, w ExtensionWriter, dst domain.Account, ps []domain.ExtPayload, req ExtInstallRequest) (*ExtInstallPlan, error) {
	keep, blocked := splitPlugins(ps, req.Scope, req.AllowPlugin)
	if len(keep) == 0 && len(blocked) > 0 {
		return &ExtInstallPlan{Summary: ExtInstallSummary{Items: mergeBlocked(nil, blocked, len(ps))}}, nil
	}
	plan, err := w.PlanExtensionInstall(ctx, dst, keep, req)
	if err != nil {
		return nil, fmt.Errorf("planificar la instalación en %s: %w", dst.Tool, err)
	}
	if plan == nil {
		return nil, fmt.Errorf("el adaptador de %s no devolvió plan de instalación", dst.Tool)
	}
	plan.Summary.Items = mergeBlocked(plan.Summary.Items, blocked, len(ps))
	return plan, nil
}

// replanWithSecrets obtiene los valores secretos reales (reveal) y rehace el
// plan con ellos. Si lo que se haría ya no es lo que el usuario aceptó,
// termina sin escribir nada.
func replanWithSecrets(ctx context.Context, pv *ExtPreview, w ExtensionWriter, ps []domain.ExtPayload, req ExtInstallRequest, reveal secretReveal) error {
	if err := reveal(ctx, ps); err != nil {
		return err
	}
	plan, err := planInstall(ctx, w, pv.To.Account, ps, req)
	if err != nil {
		return err
	}
	if !slices.Equal(pv.Plan.Summary.Items, plan.Summary.Items) {
		return errors.New("el plan cambió al descifrar los secretos y no se escribió nada: repite el comando")
	}
	pv.Plan = plan
	return nil
}

// dryRun muestra el plan y simula la instalación sin escribir.
func (e *Extensions) dryRun(ctx context.Context, pv *ExtPreview, c Confirmer) (*ExtTransferResult, error) {
	out := &ExtTransferResult{Preview: pv, DryRun: true}
	if err := review(ctx, c, pv); err != nil {
		return nil, err
	}
	if len(pv.Plan.Install.Ops) == 0 {
		return out, nil
	}
	r, err := e.d.FS.Apply(ctx, pv.Plan.Install, fsplan.ApplyOptions{Now: e.now(), DryRun: true})
	out.Install = r
	if err != nil {
		return out, fmt.Errorf("simular la instalación de extensiones: %w", err)
	}
	return out, nil
}

// apply ejecuta el plan ya confirmado. Si ctx ya estaba cancelado no
// empieza; una vez empezado, la cancelación no lo corta.
func (e *Extensions) apply(ctx context.Context, pv *ExtPreview) (*ExtTransferResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("instalación de extensiones: %w", err)
	}
	r, err := e.d.FS.Apply(context.WithoutCancel(ctx), pv.Plan.Install, fsplan.ApplyOptions{Now: e.now()})
	out := &ExtTransferResult{Preview: pv, Install: r}
	if err != nil {
		return out, fmt.Errorf("instalar las extensiones: %w", err)
	}
	return out, nil
}
