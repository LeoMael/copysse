package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// Run es lo que ejecuta la sesión tmux del traspaso (`copysse handoff run
// ID`): reanuda la conversación con el agente en la carpeta de trabajo, en
// la cuenta de aquí y, si llegó una, con la llave del traspaso, que se lee
// ahora del archivo 0600 y se borra en el acto: solo queda en el entorno
// del agente (nunca en la orden, en el de tmux ni en el disco). Solo vuelve
// si no se pudo ejecutar.
func (s *HandoffServer) Run(ctx context.Context, hubDir, id string) error {
	s.sweep(hubDir)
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
		if env, err = s.withToken(t, hubDir, id, env); err != nil {
			return err
		}
	}
	return s.d.Exec.Exec(h.Cwd, argv, env)
}

// withToken añade la llave del traspaso al entorno del agente y borra su
// archivo. Solo sirve para el primer arranque: si el agente se vuelve a
// lanzar en el panel, ya no está.
func (s *HandoffServer) withToken(t Tool, hubDir, id string, env []string) ([]string, error) {
	v, ok := As[TokenEnvVarer](t)
	tok, err := s.d.Space.TakeToken(hubDir, id)
	defer clear(tok)
	if err != nil {
		return nil, fmt.Errorf("leer la llave del traspaso: %w", err)
	}
	if !ok || len(tok) == 0 {
		return nil, errors.New("la llave del traspaso ya se usó (solo vale para el primer arranque del agente): " +
			"inicia sesión aquí o trae el trabajo de vuelta y pásalo otra vez")
	}
	return append(env, v.TokenEnvVar()+"="+string(tok)), nil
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
