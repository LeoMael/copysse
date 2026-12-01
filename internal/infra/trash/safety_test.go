package trash

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
)

const short = 30 * time.Millisecond

func (a *account) putOK() {
	a.t.Helper()
	if _, err := a.store.Put(context.Background(), a.put); err != nil {
		a.t.Fatal(err)
	}
}

// restored exige que la cuenta esté como before (las líneas del registro
// compartido vuelven al final) y que no quede nada en la papelera.
func (a *account) restored(before map[string]string, what string) {
	a.t.Helper()
	delete(before, "index.jsonl")
	got := a.tree()
	for k, v := range before {
		if got[k] != v {
			a.t.Errorf("%s: %s = %q, quiero %q", what, k, got[k], v)
		}
	}
	if len(got) != len(before)+1 || strings.Count(got["index.jsonl"], `"id":"c"`) != 2 {
		a.t.Errorf("%s: %v", what, got)
	}
	a.noEntries(what)
}

func (a *account) noEntries(what string) {
	a.t.Helper()
	ents, _ := os.ReadDir(a.store.Dir)
	for _, e := range ents {
		if e.IsDir() {
			a.t.Errorf("%s: queda %s en la papelera", what, e.Name())
		}
	}
}

func exdev(src, dst string) error {
	return &os.LinkError{Op: "rename", Old: src, New: dst, Err: syscall.EXDEV}
}

// A3: dos restauraciones a la vez. La segunda espera y, si no llega su turno,
// dice que la papelera está en uso; el registro nunca se pierde.
func TestTwoRestores(t *testing.T) {
	a := newAccount(t)
	before := a.tree()
	a.putOK()
	other, inside := a.store, 0
	other.Wait = short
	a.store.Mover = fsx.Mover{Rename: func(src, dst string) error {
		if dst == a.path("projects/p/c") {
			inside++
			if _, err := other.Restore(context.Background(), id1, a.base, false); !errors.Is(err, app.ErrTrashBusy) {
				t.Errorf("a la vez: %v", err)
			}
			if err := other.Delete(context.Background(), id1); !errors.Is(err, app.ErrTrashBusy) {
				t.Errorf("borrar a la vez: %v", err)
			}
			if _, err := other.Sweep(context.Background(), time.Now()); !errors.Is(err, app.ErrTrashBusy) {
				t.Errorf("barrer a la vez: %v", err)
			}
			if _, err := other.Put(context.Background(), a.put); !errors.Is(err, app.ErrTrashBusy) {
				t.Errorf("mover a la vez: %v", err)
			}
		}
		return os.Rename(src, dst)
	}}
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil || inside != 1 {
		t.Fatal(err, inside)
	}
	a.restored(before, "dos restauraciones")
}

// A3: muchas órdenes de verdad a la vez: solo una restaura y nada se pierde.
func TestManyRestores(t *testing.T) {
	a := newAccount(t)
	before := a.tree()
	a.putOK()
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Store{Dir: a.store.Dir}.Restore(context.Background(), id1, a.base, false)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				done++
			} else if !errors.Is(err, app.ErrTrashMissing) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if done != 1 {
		t.Errorf("restauraron %d", done)
	}
	a.restored(before, "ocho restauraciones")
}

// A3: vaciar la papelera mientras otra orden mueve y luego deshace: lo que
// se mueve no se ve ni se puede borrar.
func TestEmptyDuringPut(t *testing.T) {
	a := newAccount(t)
	before := a.tree()
	other := a.store
	other.Wait = short
	a.fail = func(n int) error {
		if n != 2 {
			return nil
		}
		if l, ws, err := other.List(context.Background()); len(l)+len(ws) != 0 || err != nil {
			t.Errorf("se ve a medias: %v %v %v", l, ws, err)
		}
		if err := other.Delete(context.Background(), id1); err == nil {
			t.Error("otra orden lo borró")
		}
		return errors.New("se abrió")
	}
	if _, err := a.store.Put(context.Background(), a.put); err == nil {
		t.Fatal("sin error")
	}
	a.same(before, "rechazado")
	a.noEntries("rechazado")
}

// A3: si una de varias falla, ninguna se ha visto en la papelera y todas
// vuelven, con su fecha (B9).
func TestPutAllOrNothing(t *testing.T) {
	a := newAccount(t)
	a.write("projects/p/d.jsonl", "otra")
	old := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, p := range []string{"projects/p/c.jsonl", "projects/p/c/sub/a.jsonl"} {
		if err := os.Chtimes(a.path(p), old, old); err != nil {
			t.Fatal(err)
		}
	}
	before := a.tree()
	second := app.TrashPut{Files: app.ChatFiles{Log: a.path("projects/p/d.jsonl"), Owned: app.SessionPurge{Paths: []string{a.path("projects/p/d.jsonl")}}},
		Entry: domain.TrashEntry{ID: "t-20261130-000000-00000002", Base: a.base, Chat: "d", At: time.Now()}}
	second.Check = func(context.Context) error {
		if l, _, _ := a.store.List(context.Background()); len(l) != 0 {
			t.Error("la primera ya se ve")
		}
		return errors.New("abierta")
	}
	for _, mv := range []fsx.Mover{{}, {Rename: exdev}} {
		if runtime.GOOS == "windows" && mv.Rename != nil {
			continue
		}
		a.store.Mover, a.put.Entry.ID = mv, id1
		if _, err := a.store.Put(context.Background(), a.put, second); err == nil {
			t.Fatal("sin error")
		}
		delete(before, "index.jsonl") // sus líneas vuelven, al final
		got := a.tree()
		delete(got, "index.jsonl")
		if len(got) != len(before) {
			t.Errorf("%v", got)
		}
		a.noEntries("ninguna")
		for _, p := range []string{"projects/p/c.jsonl", "projects/p/c/sub/a.jsonl"} {
			if fi, err := os.Stat(a.path(p)); err != nil || !fi.ModTime().Equal(old) {
				t.Errorf("%s: %v %v", p, fi.ModTime(), err)
			}
		}
	}
}

// A3 y B8: nunca se borra de la papelera lo que el manifiesto no nombra.
func TestRestoreKeepsUnknownFiles(t *testing.T) {
	a := newAccount(t)
	a.putOK()
	extra := filepath.Join(a.store.Dir, id1, filesName, "suelto.txt")
	if err := os.WriteFile(extra, []byte("mío"), 0o600); err != nil {
		t.Fatal(err)
	}
	back, err := a.store.Restore(context.Background(), id1, a.base, false)
	if err != nil || !back.Left {
		t.Fatalf("%+v %v", back, err)
	}
	if data, err := os.ReadFile(extra); err != nil || string(data) != "mío" {
		t.Error(err)
	}
}

// M2: copysse muere copiando entre discos la carpeta hermana, con el registro
// ya en la papelera y una copia a medias.
func TestDieCopying(t *testing.T) {
	a := newAccount(t)
	before := a.tree()
	dead := a.store
	dead.Mover = fsx.Mover{Rename: func(src, dst string) error {
		if src == a.path("projects/p/c") {
			part := filepath.Join(filepath.Dir(dst), fsx.DefaultPart+id1+"-123", "c", "sub")
			if err := errors.Join(os.MkdirAll(part, 0o700), os.WriteFile(filepath.Join(part, "a.jsonl"), []byte("s"), 0o600)); err != nil {
				t.Error(err)
			}
			panic("SIGKILL")
		}
		return os.Rename(src, dst)
	}}
	func() {
		defer func() { _ = recover() }()
		_, _ = dead.Put(context.Background(), a.put)
	}()
	l := a.entries()
	if len(l) != 1 || l[0].State() != domain.TrashIncomplete || len(l[0].Check.InPlace) != 3 {
		t.Fatalf("%+v", l)
	}
	later := time.Now().Add(400 * 24 * time.Hour)
	for range 2 { // caducada, pero a medias: se guarda
		if sw, err := a.store.Sweep(context.Background(), later); err != nil || sw.Deleted != 0 || sw.Held != 1 {
			t.Errorf("%+v %v", sw, err)
		}
		later = later.Add(48 * time.Hour)
	}
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil {
		t.Fatal(err)
	}
	a.same(before, "recuperada")
	a.noEntries("recuperada")
}

// M2: muere borrando el original, con la copia ya entera: el original está
// incompleto y la copia tiene lo que falta.
func TestDieRemovingOriginal(t *testing.T) {
	a := newAccount(t)
	a.write("projects/p/c/uno.txt", "único")
	before := a.tree()
	a.putOK()
	a.write("projects/p/c/sub/a.jsonl", "sub") // lo que no se llegó a borrar
	if l := a.entries(); len(l) != 1 || l[0].State() != domain.TrashClash {
		t.Fatalf("%+v", l)
	}
	if _, err := a.store.Restore(context.Background(), id1, a.base, false); err != nil {
		t.Fatal(err)
	}
	a.restored(before, "mezclada")
}

// M2: entre discos, parte del original no se puede borrar: se deshace del
// todo.
func TestPartialRemoveRollsBack(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("permisos de Unix")
	}
	a := newAccount(t)
	a.write("projects/p/c/a-borrable.txt", "único")
	before := a.tree()
	if err := os.Chmod(a.path("projects/p/c/sub"), 0o500); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(a.path("projects/p/c/sub"), 0o700) }()
	a.store.Mover = fsx.Mover{Rename: exdev}
	if _, err := a.store.Put(context.Background(), a.put); err == nil {
		t.Fatal("sin error")
	}
	a.same(before, "deshecho")
	a.noEntries("deshecho")
}

// M2: se abre con todo movido y el agente recrea el registro. No se pisa lo
// nuevo ni se pierde lo viejo, ni caduca; --partial lo deja al lado.
func TestReopened(t *testing.T) {
	ctx := context.Background()
	a := newAccount(t)
	a.fail = func(n int) error {
		if n == 2 {
			a.write("projects/p/c.jsonl", "línea nueva\n")
			return errors.New("abierta")
		}
		return nil
	}
	_, err := a.store.Put(ctx, a.put)
	if err == nil || !errors.Is(err, app.ErrTrashLeft) || !strings.Contains(err.Error(), id1) {
		t.Fatal(err)
	}
	l := a.entries()
	if len(l) != 1 || l[0].State() != domain.TrashClash || len(l[0].Check.Conflicts) != 1 || l[0].Check.Conflicts[0] != "projects/p/c.jsonl" {
		t.Fatalf("%+v", l)
	}
	if _, err := a.store.Restore(ctx, id1, a.base, false); !errors.Is(err, app.ErrTrashConflict) {
		t.Error(err)
	}
	back, err := a.store.Restore(ctx, id1, a.base, true)
	if err != nil || len(back.Aside) != 1 {
		t.Fatalf("%+v %v", back, err)
	}
	got := a.tree()
	if got["projects/p/c.jsonl"] != "línea nueva\n" || got["projects/p/c.jsonl.copysse-"+id1] != "registro" || got["projects/p/c/sub/a.jsonl"] != "sub" {
		t.Errorf("%v", got)
	}
	a.noEntries("recuperada")
}

// M2: falta algo de la papelera (y de la cuenta): se dice, no caduca, y con
// partial vuelve lo demás.
func TestMissingPiece(t *testing.T) {
	ctx := context.Background()
	a := newAccount(t)
	a.putOK()
	m := newMover(a.store, filepath.Join(a.store.Dir, id1), a.entries()[0])
	if err := os.RemoveAll(m.stored(domain.TrashFile{Path: "projects/p/c"})); err != nil {
		t.Fatal(err)
	}
	if l := a.entries(); l[0].State() != domain.TrashIncomplete || len(l[0].Check.Missing) != 1 {
		t.Errorf("%+v", l)
	}
	if _, err := a.store.Restore(ctx, id1, a.base, false); !errors.Is(err, fs.ErrNotExist) {
		t.Error(err)
	}
	if _, err := a.store.Restore(ctx, id1, a.base, true); err != nil || a.tree()["projects/p/c.jsonl"] != "registro" {
		t.Error(err)
	}
	a.noEntries("parcial")
}

// M2: el registro crece mientras se copia entre discos: no se mueve y no se
// pierde nada.
func TestGrowsWhileCopying(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("EXDEV es de Unix")
	}
	a := newAccount(t)
	log := a.path("projects/p/c.jsonl")
	if err := os.WriteFile(log, []byte(strings.Repeat("x", 64<<20)), 0o600); err != nil {
		t.Fatal(err)
	}
	stop, grown := make(chan bool), make(chan bool)
	go func() { // el agente
		defer close(grown)
		for {
			select {
			case <-stop:
				return
			default:
			}
			if f, err := os.OpenFile(log, os.O_APPEND|os.O_WRONLY, 0); err == nil {
				_, _ = f.WriteString("\nL")
				_ = f.Close()
			}
		}
	}()
	a.store.Mover = fsx.Mover{Rename: exdev}
	_, err := a.store.Put(context.Background(), a.put)
	close(stop)
	<-grown
	if err == nil {
		t.Fatal("se movió mientras crecía")
	}
	if fi, err := os.Stat(log); err != nil || fi.Size() <= 64<<20 {
		t.Error(fi, err)
	}
	a.noEntries("deshecho")
}

// M6: lo medido ya no es lo que se enseñó.
func TestSeenChanged(t *testing.T) {
	a := newAccount(t)
	seen, err := a.store.Measure(context.Background(), a.base, a.put.Files.Owned)
	if err != nil {
		t.Fatal(err)
	}
	a.put.Seen = seen
	a.write("projects/p/c/sub/a.jsonl", "sus") // mismo tamaño, otra fecha
	now := time.Now().Add(time.Minute)
	if err := os.Chtimes(a.path("projects/p/c/sub/a.jsonl"), now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.Put(context.Background(), a.put); !errors.Is(err, app.ErrChatTouched) {
		t.Error(err)
	}
	a.noEntries("cambió")
}

// M4: sin fecha no caduca; la del archivo del manifiesto y la del id cuentan;
// y un reloj adelantado no basta para borrar.
func TestSweep(t *testing.T) {
	ctx := context.Background()
	a := newAccount(t)
	a.putOK()
	e := a.entries()[0]
	now := e.Expires().Add(time.Hour)
	sweep := func(at time.Time, want int, what string) {
		t.Helper()
		if sw, err := a.store.Sweep(ctx, at); err != nil || sw.Deleted != want {
			t.Errorf("%s: %+v %v", what, sw, err)
		}
	}
	sweep(now, 0, "se ve caducada por primera vez")
	sweep(now.Add(time.Hour), 0, "una hora después")
	sweep(time.Now(), 0, "el reloj vuelve a su sitio")
	sweep(now.Add(48*time.Hour), 0, "otra vez adelantado: la cuenta empieza de nuevo")
	sweep(now.Add(47*time.Hour), 0, "retrocede")
	sweep(now.Add(60*time.Hour), 0, "aún no hace un día")
	sweep(now.Add(80*time.Hour), 1, "caducada desde hace un día")
	a.noEntries("barrida")
}

func TestExpiryDates(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		e    domain.TrashEntry
		want time.Time
	}{"manifiesto": {domain.TrashEntry{ID: "t-20260101-000000-00000001", At: at}, at},
		"archivo": {domain.TrashEntry{ID: "t-20260101-000000-00000001", At: at, Stamp: at.Add(time.Hour)}, at.Add(time.Hour)},
		"id":      {domain.TrashEntry{ID: "t-20260301-000000-00000001", At: at}, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)},
		"nada":    {domain.TrashEntry{ID: "t-20260101-000000-00000001", Stamp: at}, time.Time{}}} {
		if got := c.e.Since(); !got.Equal(c.want) {
			t.Errorf("%s: %v", name, got)
		}
		if c.want.IsZero() && (c.e.Expired(at.Add(1e6*time.Hour)) || !c.e.Expires().IsZero()) {
			t.Errorf("%s: caduca", name)
		}
	}
	a := newAccount(t)
	a.put.Entry.At = time.Time{}
	a.putOK()
	if sw, err := a.store.Sweep(context.Background(), at.Add(1e6*time.Hour)); err != nil || sw != (app.TrashSweep{}) || len(a.entries()) != 1 {
		t.Errorf("%+v %v", sw, err)
	}
}

// Lo que dejó una orden que murió antes de mover nada desaparece solo.
func TestSettleLeftovers(t *testing.T) {
	a := newAccount(t)
	before := a.tree()
	e, err := a.store.describe(context.Background(), a.put)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := a.store.create(*e)
	if err != nil {
		t.Fatal(err)
	}
	m := newMover(a.store, dir, *e) // murió copiando lo primero: el original sigue entero
	part := filepath.Join(filepath.Dir(m.stored(e.Files[0])), fsx.DefaultPart+id1+"-7")
	if err := errors.Join(os.MkdirAll(part, 0o700), os.WriteFile(filepath.Join(part, "c.jsonl"), []byte("reg"), 0o600)); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(a.store.Dir, moving+"t-20261130-000000-00000009")
	if err := os.Mkdir(empty, 0o700); err != nil {
		t.Fatal(err)
	}
	if l := a.entries(); len(l) != 0 {
		t.Errorf("%+v", l)
	}
	a.noEntries("sin nada")
	a.same(before, "sin nada")
	// Uno sin manifiesto pero con archivos se deja: no se sabe qué es.
	if err := errors.Join(os.MkdirAll(filepath.Join(empty, filesName), 0o700), os.WriteFile(filepath.Join(empty, filesName, "x"), nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	a.entries()
	if _, err := os.Stat(filepath.Join(empty, filesName, "x")); err != nil {
		t.Error(err)
	}
}

// Los fallos, en cualquier punto, y las cancelaciones no dejan descriptores,
// gorutinas, candados ni temporales.
func TestNoLeaks(t *testing.T) {
	ctx := context.Background()
	gone, cancel := context.WithCancel(ctx)
	cancel()
	boom := errors.New("boom")
	a := newAccount(t)
	a.putOK() // el candado y las carpetas ya existen
	if _, err := a.store.Restore(ctx, id1, a.base, false); err != nil {
		t.Fatal(err)
	}
	files, routines := openFDs(), runtime.NumGoroutine()
	for i := range 20 {
		for n := 1; n <= 5; n++ { // falla el movimiento n (o la comprobación, o la copia entre discos)
			moves := 0
			a.check, a.fail = 0, func(c int) error { return map[bool]error{true: boom}[n == 5 && c == 2] }
			a.store.Mover = fsx.Mover{Rename: func(src, dst string) error {
				if moves++; moves == n && n < 5 {
					return boom
				}
				if i%2 == 0 && runtime.GOOS != "windows" {
					return exdev(src, dst)
				}
				return os.Rename(src, dst)
			}}
			if _, err := a.store.Put(ctx, a.put); !errors.Is(err, boom) {
				t.Fatalf("%d: %v", n, err)
			}
		}
		a.store.Mover, a.check, a.fail = fsx.Mover{}, 0, nil
		if _, err := a.store.Put(gone, a.put); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		a.putOK()
		if _, err := a.store.Restore(gone, id1, a.base, false); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		a.store.Mover = fsx.Mover{Rename: func(string, string) error { return boom }}
		if _, err := a.store.Restore(ctx, id1, a.base, false); !errors.Is(err, boom) {
			t.Fatal(err)
		}
		a.store.Mover = fsx.Mover{}
		if _, err := a.store.Sweep(gone, time.Now()); err == nil {
			t.Fatal("cancelado")
		}
		if _, err := a.store.Restore(ctx, id1, a.base, false); err != nil {
			t.Fatal(err)
		}
	}
	if n := openFDs(); n > files {
		t.Errorf("descriptores: %d antes, %d después", files, n)
	}
	if n := runtime.NumGoroutine(); n > routines {
		t.Errorf("gorutinas: %d antes, %d después", routines, n)
	}
	a.noEntries("fallos")
	for p := range a.tree() {
		if strings.Contains(p, fsx.DefaultPart) || strings.Contains(p, ".tmp-") {
			t.Errorf("temporal: %s", p)
		}
	}
	if l, err := a.store.lock(ctx, noWait); err != nil {
		t.Errorf("candado sin soltar: %v", err)
	} else {
		l.Release()
	}
}

func openFDs() int {
	ents, _ := os.ReadDir("/proc/self/fd")
	return len(ents)
}
