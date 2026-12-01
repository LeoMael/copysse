//go:build !windows

package remote

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

func sshScript(t *testing.T, body string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ssh")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func fds() int {
	ents, _ := os.ReadDir("/proc/self/fd")
	return len(ents)
}

// Un ssh que se cuelga (sin leer, o leyendo una entrada que no acaba) muere
// al cancelar o al vencer el tiempo, y no deja procesos, gorutinas ni
// descriptores.
func TestExecCancelNoLeaks(t *testing.T) {
	pids := filepath.Join(t.TempDir(), "pids")
	srv := domain.Server{Target: "u@h"}
	// Uno no lee la entrada; el otro sí, y nunca contesta.
	hang := sshScript(t, "echo $$ >> '"+pids+"'; exec sleep 60")
	reads := sshScript(t, "echo $$ >> '"+pids+"'; exec cat >/dev/null")
	routines, files := runtime.NumGoroutine(), fds()
	for i := range 10 {
		for _, bin := range []string{hang, reads} {
			pr, pw := io.Pipe()
			wrote := make(chan struct{})
			go func() {
				defer close(wrote)
				for {
					if _, err := pw.Write(make([]byte, 64<<10)); err != nil {
						return
					}
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
			s, want := SSH{Bin: bin}, context.DeadlineExceeded
			if i%2 == 0 {
				s.Timeout, want = 60*time.Millisecond, sys.ErrTimeout
				cancel()
				ctx, cancel = context.WithCancel(context.Background())
			}
			if _, err := s.Exec(ctx, srv, []string{"x"}, pr, &bytes.Buffer{}); !errors.Is(err, want) {
				t.Errorf("%v, se esperaba %v", err, want)
			}
			cancel()
			_ = pr.Close()
			<-wrote
		}
	}
	if n := sys.Running(); n != 0 {
		t.Errorf("%d programas en marcha", n)
	}
	for end := time.Now().Add(5 * time.Second); (runtime.NumGoroutine() > routines || fds() > files) && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	if runtime.NumGoroutine() > routines || fds() > files {
		t.Errorf("gorutinas %d → %d, descriptores %d → %d", routines, runtime.NumGoroutine(), files, fds())
	}
	data, _ := os.ReadFile(pids)
	for _, p := range strings.Fields(string(data)) {
		pid, _ := strconv.Atoi(p)
		if err := syscall.Kill(pid, 0); err == nil {
			t.Errorf("el ssh %d sigue vivo", pid)
		}
	}
}

// Cerrar las conexiones maestras: una vez por servidor usado con ExecShared,
// sin conectar, y sin nada si no se multiplexa.
func TestStopMasters(t *testing.T) {
	log := filepath.Join(t.TempDir(), "argv")
	bin := sshScript(t, "echo \"$*\" >> '"+log+"'")
	s := SSH{Bin: bin, ControlDir: "/run/c", Masters: &Masters{}}
	ctx := context.Background()
	for _, target := range []string{"u@a", "u@a", "u@b"} {
		if _, err := s.ExecShared(ctx, domain.Server{Target: target}, []string{"x"}, nil, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Exec(ctx, domain.Server{Target: "admin@c"}, []string{"x"}, nil, io.Discard); err != nil {
		t.Fatal(err)
	}
	s.StopMasters(ctx)
	s.StopMasters(ctx) // ya no hay
	data, _ := os.ReadFile(log)
	for target, n := range map[string]int{"u@a": 1, "u@b": 1, "admin@c": 0} {
		if got := strings.Count(string(data), "-O stop -o BatchMode=yes -o ControlPath=/run/c/%C -- "+target+"\n"); got != n {
			t.Errorf("%s: %d veces\n%s", target, got, data)
		}
	}
	SSH{Bin: bin}.StopMasters(ctx)
	none := SSH{Bin: bin, Masters: &Masters{}}
	if _, err := none.ExecShared(ctx, domain.Server{Target: "u@a"}, []string{"x"}, nil, io.Discard); err != nil {
		t.Fatal(err)
	}
	none.StopMasters(ctx)
	if after, _ := os.ReadFile(log); strings.Count(string(after), "-O stop") != 2 {
		t.Errorf("sin multiplexar no hay nada que cerrar:\n%s", after)
	}
}
