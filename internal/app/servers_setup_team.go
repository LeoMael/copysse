package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// setupTeam prepara el usuario de un grupo, copysse-<grupo>, con UNA
// conexión como administrador (docs/SERVIDOR.md §14). Como el personal: sin
// contraseña ni sudo, y lo de dentro de su carpeta lo hace el propio
// usuario. Además, cada miembro entra con su llave limitada por la orden
// forzada del grupo (la «puerta»): solo las órdenes del almacén de ese grupo,
// sin shell, pty ni reenvíos. Añadir o quitar un miembro es añadir o quitar
// su línea. Con la llave de este equipo, el servidor queda registrado como
// el del grupo; con --member-key (la de otra persona) o --remove-member, no.
// Quitar a un miembro lo quita también de la lista de miembros del índice
// si este equipo tiene la llave del grupo (forgetMember).
func (s *Servers) setupTeam(ctx context.Context, req ServerSetupRequest, c Confirmer) (*ServerSetupResult, error) {
	admin, srv, err := teamTargets(req)
	if err != nil {
		return nil, err
	}
	member := s.memberLabel(req)
	preq, err := teamProvision(req, srv, member)
	if err != nil {
		return nil, err
	}
	local := req.MemberKey == "" && req.RemoveMember == ""
	key, err := s.teamKey(ctx, req)
	if err != nil {
		return nil, err
	}
	if preq.Sudo, err = s.adminSudo(ctx, admin); err != nil {
		return nil, err
	}
	if key != nil && !preq.Remove {
		preq.PublicKey = key.Public
	}
	pv := &ServerSetupPreview{Admin: admin.Target, Target: srv.Target, User: preq.User, Key: key, CreateKey: local && key == nil,
		Sudo: preq.Sudo, Command: s.d.Provisioner.Describe(admin, preq), Team: req.Team, Member: member, Remove: preq.Remove,
		Warnings: teamPreviewWarnings(preq)}
	if err := gateAsk(ctx, c, pv, setupConfirmations(pv, false)...); err != nil {
		return nil, err
	}
	res, err := s.runSetup(ctx, admin, srv, preq, pv, local, c)
	if err == nil && preq.Remove {
		s.forgetMember(ctx, srv, member, res)
	}
	return res, userAccountError(err, req.Admin, preq.User)
}

// teamProvision es lo que se hará como root en un grupo (sin la llave ni
// el modo de sudo): el tope del almacén sale de --max-store.
func teamProvision(req ServerSetupRequest, srv domain.Server, member string) (ProvisionRequest, error) {
	if err := domain.ValidKeyLabel(member); err != nil {
		return ProvisionRequest{}, usageError("%v", err)
	}
	preq := ProvisionRequest{User: domain.TeamUser(req.Team), HubDir: hubRel(srv.Hub()), Team: req.Team, Member: member,
		Remove: req.RemoveMember != "", MaxStore: domain.DefaultTeamMaxStore}
	if !preq.Remove {
		preq.PublicKey = "ssh-ed25519 …"
	}
	if req.MaxStore != "" {
		n, err := domain.ParseStoreSize(req.MaxStore)
		if err != nil {
			return preq, flagsError("--max-store: "+err.Error(), "el tope del almacén: "+err.Error())
		}
		preq.MaxStore, preq.MaxStoreSet = n, true
	}
	return preq, nil
}

// adminSudo pregunta cómo se hace root el administrador (sin contraseña).
func (s *Servers) adminSudo(ctx context.Context, admin domain.Server) (string, error) {
	sudo, err := s.d.Provisioner.SudoMode(ctx, admin)
	if err != nil {
		return "", err
	}
	if sudo == SudoNone {
		return "", fmt.Errorf("%w: %s no es root ni tiene sudo", ErrEnvIncomplete, admin.Target)
	}
	return sudo, nil
}

const ownTeamUser = "la cuenta de un grupo la crea siempre copysse, y una que ya existía solo vale si es suya"

// teamTargets valida el grupo y deriva el administrador y el servidor del
// grupo (copysse-<grupo>@host, con el nombre --name o <equipo>-<grupo>).
func teamTargets(req ServerSetupRequest) (domain.Server, domain.Server, error) {
	if err := domain.ValidTeamName(req.Team); err != nil {
		return domain.Server{}, domain.Server{}, usageError("%v", err)
	}
	user := domain.TeamUser(req.Team)
	if req.User != "" && req.User != DefaultServerUser && req.User != user {
		return domain.Server{}, domain.Server{}, flagsError("con --team el usuario es siempre "+user,
			"el usuario de un grupo es siempre "+user)
	}
	if req.MemberKey != "" && req.RemoveMember != "" {
		return domain.Server{}, domain.Server{}, flagsError("--member-key añade un miembro y --remove-member lo quita: elige uno",
			"no se puede añadir y quitar a un miembro a la vez")
	}
	if req.Default {
		return domain.Server{}, domain.Server{}, errTeamDefault
	}
	if req.Adopt {
		return domain.Server{}, domain.Server{}, flagsError("--adopt no va con --team: "+ownTeamUser, ownTeamUser)
	}
	r := req
	r.User = user
	if r.Name == "" {
		host := req.Admin[strings.LastIndex(req.Admin, "@")+1:]
		r.Name = teamServerName(domain.ServerNameFor(host), req.Team)
	}
	admin, srv, err := setupTargets(r)
	srv.Team, srv.Default = req.Team, false
	return admin, srv, err
}

// teamServerName es "<equipo>-<grupo>", recortado a lo que admite un nombre
// de servidor.
func teamServerName(host, team string) string {
	max := 32 - len(team) - 1
	if len(host) > max {
		host = strings.TrimRight(host[:max], "-")
	}
	return host + "-" + team
}

// memberLabel es la etiqueta de la llave en el servidor: --remove-member,
// --member o, si no, el usuario de este equipo en minúsculas y sin signos.
func (s *Servers) memberLabel(req ServerSetupRequest) string {
	switch {
	case req.RemoveMember != "":
		return req.RemoveMember
	case req.Member != "":
		return req.Member
	case s.d.Me != nil:
		return keyLabelFor(s.d.Me().Name)
	}
	return "miembro"
}

func keyLabelFor(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 32 {
		out = strings.TrimRight(out[:32], "-")
	}
	if out == "" {
		return "miembro"
	}
	return out
}

// teamKey es la llave que se añade: la de otro miembro (--member-key, solo
// la pública) o la de este equipo (nil si hay que crearla). Quitar un
// miembro no necesita llave.
func (s *Servers) teamKey(ctx context.Context, req ServerSetupRequest) (*SSHKey, error) {
	switch {
	case req.RemoveMember != "":
		return nil, nil
	case req.MemberKey != "":
		key, err := s.d.SSHKeys.FindKey(ctx, req.MemberKey)
		if err != nil {
			return nil, err
		}
		if key == nil {
			return nil, usageError("no encuentro la llave pública del miembro en %s", req.MemberKey)
		}
		return key, nil
	}
	return s.d.SSHKeys.FindKey(ctx, req.KeyPath)
}
