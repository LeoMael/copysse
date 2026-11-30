package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// forgetMember quita del índice del grupo a quien se le acaba de quitar la
// llave, si este equipo tiene la llave del grupo; si no, o si falla, lo dice
// en un aviso: la llave ya está fuera y eso no se deshace.
func (s *Servers) forgetMember(ctx context.Context, srv domain.Server, label string, res *ServerSetupResult) {
	if s.d.Members == nil {
		return
	}
	f, err := s.d.Members.ForgetMember(ctx, srv.Team, srv.Target, label)
	switch {
	case err != nil:
		res.Warnings = append(res.Warnings, setupWarn("la llave de %s ya está fuera, pero no se pudo quitar de la lista "+
			"de miembros del grupo: %v", label, err))
	case !f.Joined:
		res.Warnings = append(res.Warnings, setupWarn("este equipo no tiene la llave del grupo %s: la lista de miembros "+
			"seguirá nombrando a %s hasta que alguien del grupo lo quite desde su equipo (repitiendo allí esta orden)",
			srv.Team, label))
	case len(f.Forgotten) == 0:
		res.Warnings = append(res.Warnings, setupWarn("en la lista de miembros del grupo nadie se llama %s: si se unió con "+
			"otro nombre, seguirá en la lista", label))
	default:
		res.Forgotten = f.Forgotten
	}
}

// TeamMembersResult es `server setup --team G --list-members`.
type TeamMembersResult struct {
	Team   string
	Admin  string
	Target string // copysse-<grupo>@equipo
	User   string
	Keys   TeamKeys
}

// ListTeamMembers lista las llaves del usuario de un grupo (las etiquetas
// que usa --remove-member) con UNA conexión como administrador y sin
// cambiar nada: como root solo se comprueba la cuenta, y authorized_keys lo
// lee el propio usuario. No pide confirmación (no cambia nada); la
// contraseña de sudo, si hace falta, sí.
func (s *Servers) ListTeamMembers(ctx context.Context, req ServerSetupRequest) (*TeamMembersResult, error) {
	if s.d.TeamKeys == nil || s.d.Provisioner == nil {
		return nil, fmt.Errorf("%w: a Servers le falta TeamKeys o Provisioner", ErrMisconfig)
	}
	if err := listMembersCheck(req); err != nil {
		return nil, err
	}
	admin, srv, err := teamTargets(req)
	if err != nil {
		return nil, err
	}
	preq := ProvisionRequest{User: domain.TeamUser(req.Team), HubDir: hubRel(srv.Hub()), Team: req.Team}
	if preq.Sudo, err = s.adminSudo(ctx, admin); err != nil {
		return nil, err
	}
	pass, err := s.sudoPass(ctx, preq.Sudo)
	if err != nil {
		return nil, err
	}
	keys, err := s.d.TeamKeys.ListTeamKeys(ctx, admin, preq, pass)
	if err != nil {
		return nil, userAccountError(err, req.Admin, preq.User)
	}
	return &TeamMembersResult{Team: req.Team, Admin: admin.Target, Target: srv.Target, User: preq.User, Keys: *keys}, nil
}

// listMembersCheck: --list-members va con --team y sin nada que cambie.
func listMembersCheck(req ServerSetupRequest) error {
	if req.Team == "" {
		return flagsError("--list-members va con --team", "las llaves que se listan son las de un grupo")
	}
	if req.Member != "" || req.MemberKey != "" || req.RemoveMember != "" || req.MaxStore != "" {
		return flagsError("--list-members solo lista: no va con --member, --member-key, --remove-member ni --max-store",
			"listar las llaves de un grupo no cambia nada: hazlo aparte")
	}
	return nil
}

// sudoPass pide la contraseña de sudo si el servidor la necesita.
func (s *Servers) sudoPass(ctx context.Context, sudo string) (string, error) {
	if sudo != SudoPassword {
		return "", nil
	}
	return s.d.Passphrases.Passphrase(ctx, PassSudo, false)
}
