package hub

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Regresión de M3 (docs/AUDITORIA_FASE2.md): hub.sh en modo puerta con un
// df falso que da como disponible lo que queda de un disco de TOTAL KiB
// después de lo que ocupa el almacén (la lógica de room, no un disco real).

// fakeDF es el df falso: «df -Pk CARPETA» con TOTAL - du(STORE) disponibles.
const fakeDF = `#!/bin/sh
used=$(du -sk "$STORE" | { read -r a _ && echo "$a"; })
echo "Filesystem 1024-blocks Used Available Capacity Mounted on"
echo "falso $TOTAL $used $((TOTAL - used)) 1% /"
`

// diskHub es el usuario de un grupo con su almacén y un df falso.
type diskHub struct {
	home string
	env  []string
}

func newDiskHub(t *testing.T, totalKB int64) diskHub {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("hub.sh necesita sh")
	}
	home, bin := t.TempDir(), t.TempDir()
	mustT(t, os.WriteFile(filepath.Join(bin, "df"), []byte(fakeDF), 0o700))
	d := diskHub{home: home, env: []string{"HOME=" + home, "PATH=" + bin + ":/usr/bin:/bin", "COPYSSE_GATE=" + gateTeam,
		"STORE=" + filepath.Join(home, ".copysse-hub"), "TOTAL=" + strconv.FormatInt(totalKB, 10)}}
	if code, out := d.run(t, strings.NewReader("k"), "init", gateTeam, "team", "age1abc", "1"); code != 0 {
		t.Fatalf("init: %d %s", code, out)
	}
	return d
}

// run ejecuta «hub.sh ORDEN .copysse-hub ARGS» como lo haría la puerta.
func (d diskHub) run(t *testing.T, in io.Reader, op string, args ...string) (int, string) {
	t.Helper()
	cmd := d.cmd(in, op, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	return exitCode(t, cmd.Run()), out.String()
}

func (d diskHub) cmd(in io.Reader, op string, args ...string) *exec.Cmd {
	cmd := exec.Command("sh", append([]string{"-c", script, "hub", op, ".copysse-hub"}, args...)...)
	cmd.Dir, cmd.Stdin, cmd.Env = d.home, in, d.env
	return cmd
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	mustT(t, err)
	return 0
}

// upload son las piezas de una subida con un objeto de size bytes.
func upload(size int, fill byte) (head, body, tail []byte) {
	obj := bytes.Repeat([]byte{fill}, size)
	head = frameHead("F", "objects/"+sum(obj)+".age", strconv.Itoa(size))
	tail = cat(frameHead("F", "index.age", "3"), []byte("idx"), frameHead("F", "drop", "0"), frameHead("E"))
	return head, obj, tail
}

func (d diskHub) commit(t *testing.T, size int, fill byte) int {
	t.Helper()
	h, b, tl := upload(size, fill)
	code, _ := d.run(t, bytes.NewReader(cat(h, b, tl)), "commit", gateTeam, d.rev(t), strings.Repeat("a", 64), "5", "frames")
	return code
}

func (d diskHub) rev(t *testing.T) string {
	b, err := os.ReadFile(filepath.Join(d.home, ".copysse-hub", "spaces", gateTeam, "HEAD"))
	if errors.Is(err, os.ErrNotExist) {
		return "0"
	}
	mustT(t, err)
	return strings.Fields(string(b))[0]
}

func (d diskHub) objects(t *testing.T) int {
	t.Helper()
	list, err := os.ReadDir(filepath.Join(d.home, ".copysse-hub", "spaces", gateTeam, "objects"))
	mustT(t, err)
	return len(list)
}

const (
	gib = int64(1) << 20 // en KiB
	mib = 1 << 20        // en bytes
)

// TestDiskReserveParallel: con 1 GiB de reserva y 10 MiB de margen, dos
// subidas de 8 MiB a la vez ya no pasan las dos. La primera declara su
// objeto y manda parte; la segunda, mientras tanto, sale con 19 sin dejar
// nada; la primera termina bien. Después, en secuencia, otra igual también
// falla: la reserva no se invade.
func TestDiskReserveParallel(t *testing.T) {
	d := newDiskHub(t, gib+10<<10)
	h, b, tl := upload(8*mib, 'a')
	pr, pw := io.Pipe()
	first := d.cmd(pr, "commit", gateTeam, "0", strings.Repeat("a", 64), "5", "frames")
	mustT(t, first.Start())
	go func() {
		_, _ = pw.Write(cat(h, b[:mib]))
	}()
	waitReserved(t, d)
	if code := d.commit(t, 8*mib, 'b'); code != exitNoRoom {
		t.Fatalf("la segunda subida a la vez tiene que fallar con %d: %d", exitNoRoom, code)
	}
	go func() {
		_, _ = pw.Write(cat(b[mib:], tl))
		_ = pw.Close()
	}()
	if code := exitCode(t, first.Wait()); code != 0 {
		t.Fatalf("la primera subida: %d", code)
	}
	if code := d.commit(t, 8*mib, 'c'); code != exitNoRoom {
		t.Fatalf("en secuencia, la reserva tampoco se invade: %d", code)
	}
	if n := d.objects(t); n != 1 {
		t.Fatalf("objetos en el almacén: %d", n)
	}
	if code := d.commit(t, mib, 'd'); code != 0 {
		t.Fatalf("lo que cabe sigue subiendo: %d", code)
	}
}

// waitReserved espera a que la primera subida tenga su reserva anotada.
func waitReserved(t *testing.T, d diskHub) {
	t.Helper()
	for i := 0; i < 200; i++ {
		m, _ := filepath.Glob(filepath.Join(d.home, ".copysse-hub", "spaces", gateTeam, "tmp", "*", "size"))
		if len(m) == 1 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("la primera subida no llegó a reservar")
}

// TestStoreCap: con un tope de 12 MiB en ~/.copysse-gate/max_store, una
// subida de 8 MiB cabe y la segunda sale con 20; sin el archivo no hay
// tope, con 0 tampoco, y uno que no se entiende no deja subir nada.
func TestStoreCap(t *testing.T) {
	d := newDiskHub(t, 100*gib)
	capFile := filepath.Join(d.home, GateDir, "max_store")
	mustT(t, os.MkdirAll(filepath.Dir(capFile), 0o700))
	mustT(t, os.WriteFile(capFile, []byte(strconv.Itoa(12*mib)+"\n"), 0o600))
	if code := d.commit(t, 8*mib, 'a'); code != 0 {
		t.Fatalf("la primera cabe: %d", code)
	}
	if code := d.commit(t, 8*mib, 'b'); code != exitFull {
		t.Fatalf("la segunda pasa del tope: %d", code)
	}
	mustT(t, os.WriteFile(capFile, []byte("0\n"), 0o600))
	if code := d.commit(t, 8*mib, 'c'); code != 0 {
		t.Fatalf("0 = sin tope: %d", code)
	}
	mustT(t, os.WriteFile(capFile, []byte("mucho\n"), 0o600))
	if code := d.commit(t, mib, 'd'); code != exitFull {
		t.Fatalf("un tope que no se entiende no deja subir: %d", code)
	}
	mustT(t, os.Remove(capFile))
	if code := d.commit(t, mib, 'e'); code != 0 {
		t.Fatalf("sin archivo, sin tope: %d", code)
	}
}

// TestObjectsAndProbeGate: `hub objects` lista lo que hay (nombre, tamaño y
// fecha), y probe en modo puerta no ejecuta sudo ni doas (I3); fuera de la
// puerta sí.
func TestObjectsAndProbeGate(t *testing.T) {
	d := newDiskHub(t, 100*gib)
	if code := d.commit(t, 10, 'a'); code != 0 {
		t.Fatal(code)
	}
	code, out := d.run(t, nil, "objects", gateTeam)
	if code != 0 {
		t.Fatal(code)
	}
	list, err := parseObjects(strings.TrimPrefix(out, mark))
	if err != nil || len(list) != 1 || list[0].Name != sum(bytes.Repeat([]byte{'a'}, 10)) || list[0].Size != 10 ||
		time.Since(list[0].Uploaded) > time.Hour {
		t.Fatalf("objects: %q %+v %v", out, list, err)
	}
	if code, _ := d.run(t, nil, "objects", "otro"); code != exitUsage {
		t.Fatalf("otro espacio por la puerta: %d", code)
	}
	bin := t.TempDir()
	marker := filepath.Join(bin, "llamado")
	mustT(t, os.WriteFile(filepath.Join(bin, "sudo"), []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o700))
	d.env = append(d.env, "PATH="+bin+":/usr/bin:/bin")
	if code, _ := d.run(t, nil, "probe"); code != 0 {
		t.Fatal(code)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("probe por la puerta ejecutó sudo")
	}
	d.env = append(d.env, "COPYSSE_GATE=")
	if code, _ := d.run(t, nil, "probe"); code != 0 {
		t.Fatal(code)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("fuera de la puerta, probe sí mira sudo")
	}
}

// TestGateStoreNames (I5): ni la puerta ni hub.sh aceptan ~/.ssh ni
// ~/.copysse-gate como almacén.
func TestGateStoreNames(t *testing.T) {
	_, g := newGate(t)
	for _, hub := range []string{".ssh", ".ssh/x", GateDir, GateDir + "/x"} {
		cmd := exec.Command("sh", GateDir+"/gate.sh", gateTeam, hub)
		cmd.Dir, cmd.Env = g.home, []string{"HOME=" + g.home, "PATH=/usr/bin:/bin", "SSH_ORIGINAL_COMMAND=hub spaces"}
		if code := exitCode(t, cmd.Run()); code != exitUsage {
			t.Errorf("puerta con almacén %s: %d", hub, code)
		}
		cmd = exec.Command("sh", "-c", script, "hub", "spaces", hub)
		cmd.Dir, cmd.Env = g.home, []string{"HOME=" + g.home, "PATH=/usr/bin:/bin"}
		if code := exitCode(t, cmd.Run()); code != exitUsage {
			t.Errorf("hub.sh con almacén %s: %d", hub, code)
		}
	}
}
