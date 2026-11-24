package main

import (
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest/exttest"
)

// Con -y el plan no anuncia preguntas que no se van a hacer; sin terminal ni
// -y la pregunta sale una sola vez (la del [s/N]) y el error dice por qué.
func TestExtCopyQuestionShownOnce(t *testing.T) {
	f := newExtFixture(t)
	out, err := f.run("ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--name", "skill:deploy", "-y")
	if err != nil {
		t.Fatal(err)
	}
	mustNotContain(t, out, "se te pedirá confirmar", "¿Instalar")

	out, err = f.run("ext", "copy", "--from", "claude", "--to", "claude:trabajo", "--name", "skill:deploy")
	mustFail(t, err, "cancelado, no se escribió nada", "no hay terminal para preguntar", "usa -y")
	mustNotContain(t, out, "se te pedirá confirmar")
	if n := strings.Count(out, "¿Instalar"); n != 1 {
		t.Errorf("la pregunta sale %d veces:\n%s", n, out)
	}
}

// Dos mensajes distintos: «dije que no» y «no hay terminal», en un solo sitio.
func TestCanceledMessagesDiffer(t *testing.T) {
	no := (&cliConfirmer{denied: "apply"}).canceledAs(app.ErrCanceled, "cancelado, no se escribió nada")
	noTTY := (&cliConfirmer{denied: "apply", noTTY: "preguntar"}).canceledAs(app.ErrCanceled, "cancelado, no se escribió nada")
	if no.Error() != "cancelado, no se escribió nada" {
		t.Errorf("no = %q", no)
	}
	mustContain(t, noTTY.Error(), "no hay terminal para preguntar", "usa -y")
	if errors.Is(no, errNotCanceled) || (&cliConfirmer{}).canceled(errNotCanceled) != errNotCanceled {
		t.Error("lo que no es una cancelación pasa tal cual")
	}
}

var errNotCanceled = errors.New("otro error")

// «no encuentro» y «el paquete no trae» son ErrExtNotFound y llevan la pista.
func TestExtNotFoundHints(t *testing.T) {
	f := newExtFixture(t)
	_, err := f.run("ext", "copy", "--from", "claude:trabajo", "--to", "codex", "--name", "skill:zzz", "-y")
	mustFail(t, err, "no encuentro skill:zzz", "copysse ext list --account trabajo")

	pkg := exttest.Path("pista")
	if _, err := f.run("ext", "export", "--from", "claude", "--all", "-o", pkg, "-y"); err != nil {
		t.Fatal(err)
	}
	_, err = f.run("ext", "import", pkg, "--name", "skill:zzz", "-y")
	mustFail(t, err, "el paquete no trae skill:zzz", "copysse ext import /tmp/pista.copysse --dry-run")
}

// --to :CUENTA toma la herramienta del paquete.
func TestExtImportToAccountOnly(t *testing.T) {
	f := newExtFixture(t)
	pkg := exttest.Path("solo-cuenta")
	if _, err := f.run("ext", "export", "--from", "claude", "--all", "-o", pkg, "-y"); err != nil {
		t.Fatal(err)
	}
	out, err := f.run("ext", "import", pkg, "--to", ":trabajo", "--dry-run")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustContain(t, out, "Destino: claude (trabajo)")
	_, err = f.run("ext", "import", pkg, "--to", ":", "--dry-run")
	mustFail(t, err, "falta el nombre de la cuenta")
}
