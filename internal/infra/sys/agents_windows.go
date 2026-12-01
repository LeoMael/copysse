//go:build windows

package sys

import (
	"context"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"copysse/internal/domain"
)

// userProcesses son los procesos de este usuario: su ejecutable y cuándo
// empezó (Windows no deja leer su carpeta ni sus archivos sin privilegios).
func userProcesses(ctx context.Context) ([]domain.Process, error) {
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = windows.CloseHandle(snap) }()
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	var out []domain.Process
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		p := domain.Process{PID: int(e.ProcessID), PPID: int(e.ParentProcessID)}
		if p.PID > 0 && fillProcess(&p, me.User.Sid) {
			out = append(out, p)
		}
	}
	return out, nil
}

// fillProcess completa p; false si no es de sid o no se puede saber.
func fillProcess(p *domain.Process, sid *windows.SID) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(p.PID))
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var tok windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &tok) != nil {
		return false
	}
	defer func() { _ = tok.Close() }()
	if u, err := tok.GetTokenUser(); err != nil || !u.User.Sid.Equals(sid) {
		return false
	}
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return false
	}
	p.Exe = windows.UTF16ToString(buf[:n])
	p.Argv = []string{p.Exe}
	var created, exited, kernel, user windows.Filetime
	if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) == nil {
		p.Started = time.Unix(0, created.Nanoseconds())
	}
	return true
}

// describeProcesses: no hay más que saber.
func describeProcesses(_ context.Context, ps []domain.Process) []domain.Process { return ps }
