package app

import (
	"context"
	"strings"
	"testing"
)

// fakePolicy es una directiva de PowerShell fija que se puede cambiar.
type fakePolicy struct {
	policy  string
	allowed bool
}

func (p *fakePolicy) ExecutionPolicy(context.Context) (string, error) { return p.policy, nil }
func (p *fakePolicy) AllowLocalScripts(context.Context) error {
	p.allowed, p.policy = true, "RemoteSigned"
	return nil
}

func checkOf(r *DoctorReport, kind string) *DoctorCheck {
	for i := range r.Checks {
		if r.Checks[i].Kind == kind {
			return &r.Checks[i]
		}
	}
	return nil
}

// Lanzadores que faltan y su carpeta fuera del PATH: dos avisos con arreglo
// ("Activar comandos …" y "Añadir al PATH"); Fix los aplica.
func TestDoctorLaunchersAndPath(t *testing.T) {
	e := newDoctorEnv()
	li := &fakeLaunchers{rep: LauncherReport{BinDir: "/home/u/.local/bin", Commands: []string{"fake-alfa", "fake-zeta"},
		Missing: []string{"fake-zeta"}}}
	up := &fakePath{canAdd: true}
	e.d.d.Launchers, e.d.d.Path = li, up
	ctx := context.Background()
	r := e.run(t)
	lc := checkOf(r, KindLaunchers)
	if lc == nil || lc.Level != CheckWarn || lc.Fix == nil || lc.Fix.ID != FixInstallLaunchersID ||
		lc.Fix.Label != "Activar comandos fake-zeta" || !strings.Contains(lc.Msg, "CMD") || lc.Detail == "" {
		t.Fatalf("lanzadores: %+v", lc)
	}
	pc := checkOf(r, KindUserPath)
	if pc == nil || pc.Level != CheckWarn || pc.Fix == nil || pc.Fix.ID != FixUserPathID || pc.Fix.Label != UserPathFixLabel {
		t.Fatalf("PATH: %+v", pc)
	}
	y := &yesConfirmer{}
	// Si el lanzador sigue faltando tras crearlo (p. ej. hay otro archivo
	// con ese nombre), el arreglo falla en vez de decir "Listo".
	if _, err := e.d.Fix(ctx, DoctorRequest{}, FixInstallLaunchersID, y); err == nil || len(li.synced) != 1 {
		t.Errorf("con un lanzador que sigue faltando, Fix debe fallar: %v %d", err, len(li.synced))
	}
	li.fixes = true
	res, err := e.d.Fix(ctx, DoctorRequest{}, FixInstallLaunchersID, y)
	if err != nil || res == nil || len(res.Written) != 1 || len(li.synced[1]) == 0 {
		t.Errorf("crear: %+v %v", res, err)
	}
	if _, err := e.d.Fix(ctx, DoctorRequest{}, FixInstallLaunchersID, y); err == nil {
		t.Error("tras crearlos ya no hay arreglo")
	}
	if res, err = e.d.Fix(ctx, DoctorRequest{}, FixUserPathID, y); err != nil || len(up.applied) != 1 ||
		up.applied[0] != "/home/u/.local/bin" || res.BackupDir != "/bk/path.txt" {
		t.Errorf("PATH: %+v %v %v", res, err, up.applied)
	}
	// En Unix no se puede: solo la pista, sin arreglo.
	up.canAdd = false
	if pc := checkOf(e.run(t), KindUserPath); pc == nil || pc.Fix != nil || !strings.Contains(pc.Detail, "export PATH=") {
		t.Errorf("PATH sin arreglo: %+v", pc)
	}
	up.on = true
	r = e.run(t)
	if c := checkOf(r, KindLaunchers); c == nil || c.Level != CheckOK {
		t.Errorf("listos: %+v", c)
	}
	if c := checkOf(r, KindUserPath); c == nil || c.Level != CheckOK {
		t.Errorf("en el PATH: %+v", c)
	}
	// Sin cuentas extra no hay nada que revisar.
	li.rep.Commands = nil
	if c := checkOf(e.run(t), KindLaunchers); c != nil {
		t.Errorf("sin comandos: %+v", c)
	}
}

// Directiva de PowerShell que impide el perfil: aviso con arreglo, y la
// línea del perfil ya no cuenta como "carga las funciones".
func TestDoctorExecPolicy(t *testing.T) {
	e := newDoctorEnv()
	pol := &fakePolicy{policy: "Restricted"}
	e.d.d.Policy = pol
	e.sh.upToDate = true
	r := e.run(t)
	pc := checkOf(r, KindPolicy)
	if pc == nil || pc.Level != CheckWarn || pc.Fix == nil || pc.Fix.ID != FixExecPolicyID ||
		!strings.Contains(pc.Fix.Text, "Set-ExecutionPolicy -Scope CurrentUser RemoteSigned") {
		t.Fatalf("directiva: %+v", pc)
	}
	if rc := checkOf(r, KindRC); rc == nil || rc.Level != CheckWarn {
		t.Errorf("el perfil no debe estar OK con la directiva Restricted: %+v", rc)
	}
	y := &yesConfirmer{}
	if _, err := e.d.Fix(context.Background(), DoctorRequest{}, FixExecPolicyID, y); err != nil || !pol.allowed || len(y.asked) != 1 {
		t.Errorf("Fix: %v %v %v", err, pol.allowed, y.asked)
	}
	r = e.run(t)
	if c := checkOf(r, KindPolicy); c == nil || c.Level != CheckOK {
		t.Errorf("tras el arreglo: %+v", c)
	}
	if rc := checkOf(r, KindRC); rc == nil || rc.Level != CheckOK {
		t.Errorf("perfil tras el arreglo: %+v", rc)
	}
}

// Un archivo de arranque sin la línea ofrece escribirla (la app de
// escritorio nunca la instalaba).
func TestDoctorInstallRCFix(t *testing.T) {
	e := newDoctorEnv()
	e.sh.plan = &RCPlan{RC: "/docs/PowerShell/profile.ps1", Shell: "pwsh", Line: ". x",
		Files: []string{"/docs/PowerShell/profile.ps1", "/docs/WindowsPowerShell/profile.ps1"}}
	rc := checkOf(e.run(t), KindRC)
	if rc == nil || rc.Fix == nil || rc.Fix.ID != FixInstallRCID || rc.Fix.Label != "Activar en PowerShell" ||
		!strings.Contains(rc.Msg, "WindowsPowerShell") || !strings.Contains(rc.Fix.Text, "WindowsPowerShell") {
		t.Fatalf("rc: %+v", rc)
	}
	res, err := e.d.Fix(context.Background(), DoctorRequest{}, FixInstallRCID, &yesConfirmer{})
	if err != nil || len(e.sh.applied) != 1 || len(res.Written) != 2 {
		t.Errorf("Fix: %+v %v %d", res, err, len(e.sh.applied))
	}
}
