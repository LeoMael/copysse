package trash

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/infra/fsx"
)

func mkdir(t *testing.T, p string) string {
	t.Helper()
	if err := errors.Join(os.MkdirAll(p, 0o700), os.WriteFile(filepath.Join(p, "a.jsonl"), []byte("x"), 0o600)); err != nil {
		t.Fatal(err)
	}
	return p
}

// N5: una restauración que murió al borrar su entrada (sin manifiesto ni
// ningún archivo) se recoge sola; con algo dentro se queda, se ve y se puede
// borrar.
func TestEntryWithoutManifest(t *testing.T) {
	ctx := context.Background()
	a := newAccount(t)
	a.putOK()
	empty, full := filepath.Join(a.store.Dir, "t-20261130-000000-0000000a"), filepath.Join(a.store.Dir, "t-20261130-000000-0000000b")
	if err := os.MkdirAll(filepath.Join(empty, filesName, "x", "y"), 0o700); err != nil {
		t.Fatal(err)
	}
	mkdir(t, filepath.Join(full, filesName))
	l, ws, err := a.store.List(ctx)
	if err != nil || len(l) != 1 || len(ws) != 1 || there(empty) {
		t.Fatalf("%v %v %v", l, ws, err)
	}
	b, err := a.store.Broken(ctx)
	if err != nil || len(b) != 1 || b[0].ID != filepath.Base(full) || b[0].Path != full || b[0].Size != 1 || b[0].Why == "" || b[0].Since().IsZero() {
		t.Fatalf("%+v %v", b, err)
	}
	if err := a.store.Delete(ctx, b[0].ID); err != nil || there(full) {
		t.Fatal(err)
	}
	if b, err := a.store.Broken(ctx); err != nil || len(b) != 0 || len(a.entries()) != 1 {
		t.Fatalf("%+v %v", b, err)
	}
	if b, err := (Store{Dir: filepath.Join(t.TempDir(), "no")}).Broken(ctx); err != nil || b != nil {
		t.Fatalf("%+v %v", b, err)
	}
}

// N6: las copias a medias entre discos se recogen también dentro de las
// carpetas (al mezclar), al restaurar y al borrar; las de otra entrada, no.
func TestPartsInside(t *testing.T) {
	ctx := context.Background()
	for _, do := range []string{"restaurar", "borrar"} {
		a := newAccount(t)
		before := a.tree()
		a.putOK()
		part := mkdir(t, a.path("projects/p/c/sub/"+fsx.DefaultPart+id1+"-123"))
		other := mkdir(t, a.path("projects/p/c/sub/"+fsx.DefaultPart+"t-20261130-000000-00000099-1"))
		if err := os.RemoveAll(other); err != nil {
			t.Fatal(err)
		}
		if do == "borrar" {
			other = mkdir(t, other)
			if err := a.store.Delete(ctx, id1); err != nil {
				t.Fatal(err)
			}
			if there(part) || !there(other) {
				t.Errorf("%s: %v %v", do, there(part), there(other))
			}
			continue
		}
		if _, err := a.store.Restore(ctx, id1, a.base, false); err != nil {
			t.Fatalf("%s: %v", do, err)
		}
		a.restored(before, do)
	}
}
