package app

import (
	"context"
	"io/fs"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

type recChmod struct{ got map[string]fs.FileMode }

func (r *recChmod) Chmod(p string, m fs.FileMode) error {
	r.got[p] = m
	return nil
}

type fixedCLI struct{ ok bool }

func (c fixedCLI) Source() (string, string, bool) {
	return "/opt/app/copysse", "/home/u/.local/bin/copysse", c.ok
}

// yesConfirmer contesta siempre sí y anota las preguntas.
type yesConfirmer struct{ asked []domain.Confirmation }

func (y *yesConfirmer) Confirm(_ context.Context, q domain.Confirmation) (bool, error) {
	y.asked = append(y.asked, q)
	return true, nil
}

func findKind(r *DoctorReport, kind string) *DoctorCheck {
	for i := range r.Checks {
		if r.Checks[i].Kind == kind && r.Checks[i].Level != CheckOK {
			return &r.Checks[i]
		}
	}
	return nil
}

// TestDoctorStructuredAndFix: las comprobaciones llevan tipo, cuenta,
// explicación y arreglo; Fix vuelve a revisar, pregunta y aplica.
func TestDoctorStructuredAndFix(t *testing.T) {
	e := newDoctorEnv()
	e.files.st["/home/u/.fake"] = FileStat{IsDir: true, Perm: 0o700}
	e.files.st["/home/u/.fake-alfa"] = FileStat{IsDir: true, Perm: 0o755}
	perms := &recChmod{got: map[string]fs.FileMode{}}
	fsi := &apptest.Installer{}
	e.d.d.Perms, e.d.d.CLI, e.d.d.FS = perms, fixedCLI{ok: true}, fsi
	e.d.d.LookPath = func(string) (string, error) { return "", fs.ErrNotExist }
	ctx := context.Background()
	r, err := e.d.RunFor(ctx, DoctorRequest{Desktop: true})
	if err != nil {
		t.Fatal(err)
	}
	home := findKind(r, "account.perms")
	if home == nil || home.Account != "alfa" || home.Fix == nil || home.Fix.Mode != 0o700 || home.Detail == "" {
		t.Fatalf("permisos: %+v", home)
	}
	path := findKind(r, KindPath)
	if path == nil || path.Level != CheckInfo || path.Fix == nil || path.Fix.ID != FixInstallCLIID {
		t.Fatalf("PATH: %+v", path)
	}
	if cli, _ := e.d.Run(ctx, ""); findKind(cli, KindPath).Level != CheckWarn {
		t.Error("en la CLI, copysse fuera del PATH sigue siendo un aviso")
	}
	c := &yesConfirmer{}
	if _, err := e.d.Fix(ctx, DoctorRequest{Desktop: true}, home.Fix.ID, c); err != nil || perms.got["/home/u/.fake-alfa"] != 0o700 ||
		len(c.asked) != 1 || c.asked[0].ID != ConfirmFix {
		t.Fatalf("chmod: %v %v %+v", err, perms.got, c.asked)
	}
	res, err := e.d.Fix(ctx, DoctorRequest{Desktop: true}, FixInstallCLIID, c)
	if err != nil || len(fsi.Plans) != 1 || fsi.Cancelable[0] {
		t.Fatalf("install: %v %+v", err, fsi.Plans)
	}
	put := fsi.Plans[0].Ops[0].(fsplan.Put)
	if put.Src != "/opt/app/copysse" || put.Dst != "/home/u/.local/bin/copysse" || put.Policy != fsplan.Replace || res.Fix.Kind != FixInstallCLI {
		t.Errorf("plan %+v", put)
	}
	if _, err := e.d.Fix(ctx, DoctorRequest{Desktop: true}, "chmod-700:/etc", c); err != ErrNoFix {
		t.Errorf("un id inventado: %v", err)
	}
}

// TestDoctorNoFixWithoutPorts: sin PermFixer ni CLI no se ofrece arreglo.
func TestDoctorNoFixWithoutPorts(t *testing.T) {
	e := newDoctorEnv()
	e.files.st["/home/u/.fake-alfa"] = FileStat{IsDir: true, Perm: 0o755}
	e.d.d.LookPath = func(string) (string, error) { return "", fs.ErrNotExist }
	e.d.d.CLI, e.d.d.FS = fixedCLI{ok: false}, &apptest.Installer{}
	r := e.run(t)
	for _, c := range r.Checks {
		if c.Fix != nil {
			t.Errorf("arreglo sin puerto: %+v", c)
		}
	}
}
