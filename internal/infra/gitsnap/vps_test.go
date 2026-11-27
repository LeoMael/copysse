package gitsnap

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// Regresiones de la prueba real en el VPS (fase 3).

// TestDirtyCountsWhatTravels: con git, los cambios de la vista previa son
// lo que viaja, sin el .env sin seguimiento que la foto deja fuera (daba 3
// y viajaban 2), como con el árbol entero.
func TestDirtyCountsWhatTravels(t *testing.T) {
	ctx := context.Background()
	root := project(t) // b.txt cambiado, nuevo.txt sin seguimiento y .env
	f, err := Snapshots{}.Inspect(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := Snapshots{}.Take(ctx, root, testID, domain.SnapshotGit)
	if err != nil {
		t.Fatal(err)
	}
	if f.Dirty != 2 || snap.Dirty != f.Dirty {
		t.Fatalf("cambios: vista previa %d, foto %d (viajan 2)", f.Dirty, snap.Dirty)
	}
}

// TestConflictLabels: las marcas de conflicto dicen «aquí» y «servidor
// (handoff ID)», no los hashes de los commits temporales.
func TestConflictLabels(t *testing.T) {
	root := project(t)
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	write(t, filepath.Join(h.WorkDir, "a.txt"), "uno\nSERVIDOR\ntres\n")
	write(t, filepath.Join(root, "a.txt"), "uno\nAQUÍ\ntres\n")
	res, _ := packMerge(t, root, *snap, &h)
	body := read(t, filepath.Join(root, "a.txt"))
	if len(res.Conflicts) != 1 || !strings.Contains(body, "<<<<<<< aquí\n") ||
		!strings.Contains(body, ">>>>>>> servidor (handoff "+testID+")\n") || regexp.MustCompile(`[0-9a-f]{40}`).MatchString(body) {
		t.Fatalf("marcas: %+v\n%s", res.Conflicts, body)
	}
}

// TestMergeWithoutSecrets: la fusión usa B sin lo sensible sin commit (el
// de refs/copysse/sensibles es B entero). Un .env que el agente deja allí
// sin commit, con uno distinto aquí que nunca viajó, no es un conflicto:
// el de aquí no se toca y el del servidor se retiene y se nombra.
func TestMergeWithoutSecrets(t *testing.T) {
	root := project(t) // con un .env aquí que no viaja
	snap, h := takeAndSend(t, root, domain.Snapshot{Kind: domain.SnapshotGit})
	write(t, filepath.Join(h.WorkDir, ".env"), "TOKEN=del-servidor\n")
	write(t, filepath.Join(h.WorkDir, "c.txt"), "del servidor\n")
	res, _ := packMerge(t, root, *snap, &h)
	if len(res.Conflicts) != 0 || !contains(res.Held, ".env") || read(t, filepath.Join(root, ".env")) != "TOKEN=secreto\n" {
		t.Fatalf("vuelta: %+v, .env aquí %q", res, read(t, filepath.Join(root, ".env")))
	}
	if read(t, filepath.Join(root, "c.txt")) != "del servidor\n" || res.SensitiveRef == "" ||
		git(t, root, "show", res.SensitiveRef+":.env") != "TOKEN=del-servidor" {
		t.Fatalf("lo demás no volvió o el .env no está en %s: %+v", res.SensitiveRef, res)
	}
	if git(t, root, "show", res.Written+":.env") != "TOKEN=secreto" {
		t.Fatal("lo escrito (W) lleva el .env del servidor")
	}
}

// TestRelabelMarkers: solo cambian las líneas de marca con uno de los
// hashes (con «:ruta» de un renombrado, «\r\n» y más de 7 caracteres).
func TestRelabelMarkers(t *testing.T) {
	l, b, s := strings.Repeat("1", 40), strings.Repeat("2", 40), strings.Repeat("3", 40)
	names := markerLabels(testID, s, l, b)
	in := "<<<<<<< " + l + "\r\nx\r\n||||||| " + s + "\r\n=======\r\n>>>>>>> " + b + ":viejo.txt\r\n" +
		"<<<<<<<< " + l + "\n<<<<<<< otra cosa\n<<<<<< " + l + "\n>>>>>>> " + b + "x\n"
	want := "<<<<<<< aquí\r\nx\r\n||||||| base\r\n=======\r\n>>>>>>> servidor (handoff " + testID + "):viejo.txt\r\n" +
		"<<<<<<<< aquí\n<<<<<<< otra cosa\n<<<<<< " + l + "\n>>>>>>> " + b + "x\n"
	if got := relabelMarkers(in, names); got != want {
		t.Fatalf("relabel:\n%q\n%q", got, want)
	}
}
