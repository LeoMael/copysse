package sys

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"
	"time"

	"copysse/internal/domain"
)

// Un proceso que termina mientras se mira no cuenta (ni como uno del que no
// se sabe qué archivos tiene, que no dejaría borrar nada).
func TestProcessThatEnds(t *testing.T) {
	for err, want := range map[error]bool{
		&fs.PathError{Op: "readlink", Path: "/proc/1/fd/3", Err: syscall.ESRCH}:  true,
		&fs.PathError{Op: "readlink", Path: "/proc/1/fd/3", Err: syscall.ENOENT}: true,
		&fs.PathError{Op: "readlink", Path: "/proc/1/fd/3", Err: syscall.EACCES}: false,
		errors.New("otro"): false,
	} {
		if got := endedErr(err); got != want {
			t.Errorf("endedErr(%v) = %v", err, got)
		}
	}
	cmd := exec.Command("/bin/true")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	dir := "/proc/" + strconv.Itoa(cmd.Process.Pid)
	for range 200 { // zombi: ha terminado, pero nadie lo ha recogido
		if hasEnded(dir) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Lstat(dir); err != nil {
		t.Fatal(err)
	}
	me := domain.Process{PID: os.Getpid()}
	got := describeProcesses(context.Background(), []domain.Process{{PID: cmd.Process.Pid}, me})
	if len(got) != 1 || got[0].PID != me.PID || !got[0].FilesKnown {
		t.Errorf("%+v", got)
	}
	_ = cmd.Wait()
	if got := describeProcesses(context.Background(), []domain.Process{{PID: cmd.Process.Pid}}); len(got) != 0 {
		t.Errorf("%+v", got)
	}
}
