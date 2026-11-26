package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// Run es lo que ejecuta la sesión tmux del traspaso (`copysse handoff run
// ID`): reanuda la conversación con el agente en la carpeta de trabajo, en
// la cuenta de aquí y, si llegó una, con la llave del traspaso, que se lee
// ahora del archivo 0600 (nunca está en la orden ni en el entorno de tmux).
// Solo vuelve si no se pudo ejecutar.
func (s *HandoffServer) Run(ctx context.Context, hubDir, id string) error {
	h, err := s.d.Space.Load(hubDir, id)
	if err != nil {
		return err
	}
	t, acc, err := s.toolAccount(ctx, h.Spec.Tool, h.Spec.Account)
	if err != nil {
		return err
	}
	argv, env, err := agentArgv(t, acc, h.Spec.Chat)
	if err != nil {
		return err
	}
	if h.Token {
		v, ok := As[TokenEnvVarer](t)
		tok, err := s.d.Space.Token(hubDir, id)
		if err != nil || !ok || tok == "" {
			return fmt.Errorf("la llave del traspaso no está: %v", err)
		}
		env = append(env, v.TokenEnvVar()+"="+tok)
	}
	return s.d.Exec.Exec(h.Cwd, argv, env)
}

// agentArgv es la orden de reanudar de la herramienta, siempre con su
// binario (no con el lanzador de una cuenta extra, que pondría su propia
// llave): la carpeta de la cuenta va en su variable.
func agentArgv(t Tool, acc domain.Account, chat string) ([]string, []string, error) {
	r, ok := As[Resumer](t)
	if !ok {
		return nil, nil, usageError("%s no sabe reanudar una conversación", t.ID())
	}
	argv, env := r.ResumeArgs(acc, chat)
	if len(argv) == 0 {
		return nil, nil, fmt.Errorf("%s no dio la orden de reanudar", t.ID())
	}
	argv = append([]string{string(t.ID())}, argv[1:]...)
	if v := t.Layout().EnvVar(); v != "" && !acc.IsMain() && acc.Home != "" {
		env = append(env, v+"="+acc.Home)
	}
	return argv, env, nil
}
