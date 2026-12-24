package remote

import (
	"context"
	"strconv"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

var _ app.SSHConnections = SSH{}

// State mira si hay una conexión maestra viva con srv (ssh -O check, que solo
// habla con un socket local).
func (s SSH) State(ctx context.Context, srv domain.Server) domain.ConnState {
	if !s.multiplexes() || srv.Validate() != nil {
		return domain.ConnUnknown
	}
	out, err := s.control(ctx, "check", srv)
	switch {
	case err != nil:
		return domain.ConnUnknown
	case out.ExitCode == 0:
		return domain.ConnConnected
	}
	return domain.ConnClosed
}

// Disconnect cierra la conexión maestra con srv (ssh -O exit), la abriera el
// copysse que la abriera. No borra nada ni conecta.
func (s SSH) Disconnect(ctx context.Context, srv domain.Server) (bool, error) {
	if !s.multiplexes() {
		return false, nil
	}
	if err := srv.Validate(); err != nil {
		return false, err
	}
	out, err := s.control(ctx, "exit", srv)
	if err != nil {
		return false, err
	}
	return out.ExitCode == 0, nil
}

func (s SSH) control(ctx context.Context, op string, srv domain.Server) (sys.Output, error) {
	return withAllowedEnv(s.Runner).Run(ctx, sys.Cmd{Bin: s.bin(), Args: s.controlArgs(op, srv), Timeout: stopTimeout})
}

// controlArgs es una orden para la conexión maestra. El puerto va porque
// forma parte del nombre del socket (%C).
func (s SSH) controlArgs(op string, srv domain.Server) []string {
	out := []string{"-O", op, "-o", "BatchMode=yes", "-o", "ControlPath=" + s.ControlDir + "/%C"}
	return append(append(out, portArgs(srv)...), "--", srv.Target)
}

func portArgs(srv domain.Server) []string {
	if srv.Port == 0 {
		return nil
	}
	return []string{"-p", strconv.Itoa(srv.Port)}
}
