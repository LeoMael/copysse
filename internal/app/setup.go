package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
)

// Preparación del equipo (ARQUITECTURA.md §6.8): todo lo que copysse
// necesita para funcionar en este equipo, pedido de una vez al principio.
// Reutiliza las comprobaciones y los arreglos de Doctor (DoctorRequest.Setup):
// no hay otra lógica. Nada pide administrador: lo que lo necesitaría (p. ej.
// una directiva de grupo) sale como Blocked y nunca se intenta.

// SetupItem es una de las cosas que el equipo necesita.
type SetupItem struct {
	ID     string // el ID del arreglo de Doctor (install-cli, user-path…)
	Title  string
	Detail string
	Needed bool // falta hacerlo
	// NeedsAdmin es siempre false: copysse solo hace cambios de tu usuario.
	// Lo que necesitaría administrador lleva Blocked.
	NeedsAdmin bool
	Blocked    string // por qué no se puede hacer aquí ("" = se puede)
	fix        *DoctorFix
}

// SetupPreview son los cambios que va a hacer Setup.Apply.
type SetupPreview struct{ Items []SetupItem }

func (*SetupPreview) isPreview() {}

// SetupApplied es el resultado de un cambio.
type SetupApplied struct {
	Item SetupItem
	Fix  *FixResult
	Err  error
}

// SetupResult es el resultado de Setup.Apply.
type SetupResult struct {
	Plan    []SetupItem // lo que se revisó
	Applied []SetupApplied
	// Marked: la preparación quedó completa (FirstRun ya no la pedirá).
	Marked bool
}

// SetupMarker guarda si la preparación ya se completó alguna vez (lo
// implementa infra/setupmark, en la carpeta de configuración de copysse).
type SetupMarker interface {
	Done() (bool, error)
	MarkDone() error
}

// setupSpec es una cosa de la preparación: su arreglo y su comprobación.
type setupSpec struct {
	id, kind, title string
}

// setupSpecs, en el orden en que se aplican (la directiva antes que el
// perfil; los lanzadores antes que el PATH).
var setupSpecs = []setupSpec{
	{FixInstallCLIID, KindPath, "Comando copysse en la carpeta de comandos de tu usuario"},
	{FixExecPolicyID, KindPolicy, "Permitir los scripts locales de PowerShell (solo tu usuario)"},
	{FixInstallRCID, KindRC, "Cargar copysse en el perfil de tu terminal"},
	{FixInstallLaunchersID, KindLaunchers, "Comandos de las cuentas extra (claude2…)"},
	{FixUserPathID, KindUserPath, "Carpeta de comandos en el PATH de tu usuario"},
	{FixTokenUserEnvID, KindTokenUserEnv, "Usar la llave de la cuenta principal en todo Windows"},
}

// Setup prepara el equipo. Se construye con NewSetup.
type Setup struct {
	doctor *Doctor
	marker SetupMarker
}

// NewSetup construye el servicio.
func NewSetup(d *Doctor, m SetupMarker) (*Setup, error) {
	if err := requireDeps("Setup", has("Doctor", d != nil), has("Marker", m != nil)); err != nil {
		return nil, err
	}
	return &Setup{doctor: d, marker: m}, nil
}

// FirstRun es true si la preparación nunca se completó en este equipo y
// algo hace falta. Si no falta nada (Plan sin ningún Needed), la marca se
// guarda sin decir nada y devuelve false: no se abre una pantalla vacía.
func (s *Setup) FirstRun(ctx context.Context) (bool, error) {
	done, err := s.marker.Done()
	if err != nil || done {
		return !done, err
	}
	items, err := s.Plan(ctx)
	if err != nil {
		return true, err
	}
	if slices.ContainsFunc(items, func(it SetupItem) bool { return it.Needed }) {
		return true, nil
	}
	if err := s.marker.MarkDone(); err != nil {
		return false, fmt.Errorf("el equipo ya está preparado, pero no pude guardar la marca: %w", err)
	}
	return false, nil
}

// Plan reúne lo que el equipo necesita, sin cambiar nada. Lo que no aplica
// aquí (p. ej. PowerShell fuera de Windows) no aparece.
func (s *Setup) Plan(ctx context.Context) ([]SetupItem, error) {
	rep, err := s.doctor.RunFor(ctx, DoctorRequest{Desktop: true, Setup: true})
	if err != nil {
		return nil, err
	}
	var out []SetupItem
	for _, sp := range setupSpecs {
		if ch, ok := pickCheck(rep, sp); ok {
			out = append(out, setupItem(sp, ch))
		}
	}
	return out, nil
}

// pickCheck elige la comprobación de sp: la que ofrece su arreglo, si no
// una bloqueada, si no una con problema y si no cualquiera.
func pickCheck(rep *DoctorReport, sp setupSpec) (DoctorCheck, bool) {
	var best DoctorCheck
	rank := -1
	for _, ch := range rep.Checks {
		if ch.Kind != sp.kind {
			continue
		}
		r := 0
		switch {
		case ch.Fix != nil && ch.Fix.ID == sp.id:
			r = 3
		case ch.Blocked != "":
			r = 2
		case ch.Level != CheckOK:
			r = 1
		}
		if r > rank {
			best, rank = ch, r
		}
	}
	return best, rank >= 0
}

func setupItem(sp setupSpec, ch DoctorCheck) SetupItem {
	it := SetupItem{ID: sp.id, Title: sp.title, Detail: ch.Msg, Blocked: ch.Blocked}
	switch {
	case ch.Fix != nil && ch.Fix.ID == sp.id:
		f := *ch.Fix
		it.Needed, it.fix = true, &f
	case ch.Blocked != "":
		it.Needed = true
	case ch.Level == CheckWarn || ch.Level == CheckFail:
		// Hay un problema que copysse no sabe arreglar solo.
		it.Needed = true
		it.Blocked = firstNonEmptyStr(ch.Detail, "copysse no puede hacerlo solo en este equipo")
	}
	return it
}

func firstNonEmptyStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Apply hace los cambios ids (vacío = todos los que faltan y se pueden
// hacer), tras mostrar el resumen de todos a c y confirmarlo una sola vez.
// Una vez confirmado no se interrumpe y no pregunta nada más; si todos van
// bien (o no falta nada), marca la preparación como completa.
func (s *Setup) Apply(ctx context.Context, ids []string, c Confirmer) (*SetupResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	items, err := s.Plan(ctx)
	if err != nil {
		return nil, err
	}
	todo, err := chooseSetup(items, ids)
	if err != nil {
		return nil, err
	}
	res := &SetupResult{Plan: items}
	if len(todo) > 0 {
		ask := domain.Confirmation{ID: ConfirmFix, Text: fmt.Sprintf("¿Hacer %s ahora? Ninguno necesita "+
			"administrador y no se preguntará nada más.", countChanges(len(todo)))}
		if err := reviewAndConfirm(ctx, c, &SetupPreview{Items: todo}, ask); err != nil {
			return nil, err
		}
		res.Applied = s.applyAll(context.WithoutCancel(ctx), todo)
	}
	var errs []error
	for _, a := range res.Applied {
		errs = append(errs, a.Err)
	}
	if err := errors.Join(errs...); err != nil {
		return res, fmt.Errorf("la preparación no terminó: %w", err)
	}
	if err := s.marker.MarkDone(); err != nil {
		return res, fmt.Errorf("preparación hecha, pero no pude guardar la marca: %w", err)
	}
	res.Marked = true
	return res, nil
}

func countChanges(n int) string {
	if n == 1 {
		return "este cambio"
	}
	return fmt.Sprintf("estos %d cambios", n)
}

// chooseSetup son los cambios pedidos que faltan y se pueden hacer. Un ID
// desconocido es un error; uno que ya no hace falta o está bloqueado se
// omite.
func chooseSetup(items []SetupItem, ids []string) ([]SetupItem, error) {
	for _, id := range ids {
		if !slices.ContainsFunc(setupSpecs, func(sp setupSpec) bool { return sp.id == id }) {
			return nil, fmt.Errorf("no reconozco el paso de preparación %q", id)
		}
	}
	var out []SetupItem
	for _, it := range items {
		if it.fix == nil || it.Blocked != "" || (len(ids) > 0 && !slices.Contains(ids, it.ID)) {
			continue
		}
		out = append(out, it)
	}
	return out, nil
}

// applyAll aplica los cambios en orden con los arreglos de Doctor.
func (s *Setup) applyAll(ctx context.Context, todo []SetupItem) []SetupApplied {
	out := make([]SetupApplied, 0, len(todo))
	for _, it := range todo {
		fr, err := s.doctor.apply(ctx, *it.fix)
		if err != nil {
			err = fmt.Errorf("%s: %w", it.Title, err)
		}
		out = append(out, SetupApplied{Item: it, Fix: fr, Err: err})
	}
	return out
}
