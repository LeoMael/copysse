package desktop

import (
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/present"
)

// Conversión de los resultados del servidor propio a los DTOs del puente.
// Los textos que no pasan por present se sanean aquí.

func serverOf(e app.ServerEntry) Server {
	spaces := make([]string, 0, len(e.Spaces))
	for _, s := range e.Spaces {
		spaces = append(spaces, san(s))
	}
	return Server{Name: san(e.Server.Name), Target: san(e.Server.Target), HubDir: san(e.Server.Hub()),
		Default: e.Server.Default, Spaces: spaces, Team: san(e.Server.Team), Port: e.Server.Port, Identity: san(e.Server.Identity), LastUsed: e.LastUsed,
		Connection: string(e.Conn), Resolved: sshDestOf(e.Resolved)}
}

// serverChecks son las comprobaciones de `server check` con el mismo tipo
// que Diagnóstico. Un aviso de peligro (p. ej. el usuario puede usar sudo)
// sale como error: va arriba, en rojo.
func serverChecks(r *app.ServerCheckResult) []Check {
	out := make([]Check, 0, len(r.Checks))
	for i, c := range r.Checks {
		ch := Check{ID: fmt.Sprintf("srv-%s-%d", c.Kind, i), Level: checkLevels[c.Level], Title: san(c.Msg),
			Detail: san(c.Detail)}
		switch {
		case c.Danger:
			ch.Level = "error"
		case ch.Level == "":
			ch.Level = "info"
		}
		if c.Level == app.CheckOK {
			ch.Detail = ""
		}
		if c.Fix != nil {
			ch.FixID, ch.FixLabel = c.Fix.ID, fixLabelOf(*c.Fix)
		}
		out = append(out, ch)
	}
	return out
}

func hubChatOf(l app.HubChatLine) HubChat {
	return HubChat{Tool: string(l.Tool), ID: san(l.ID), Title: san(l.Title), Project: san(l.Project.Name),
		Status: string(l.Status), StatusLabel: present.StatusLabel(l.Status), Size: l.Size, By: san(l.By)}
}

func hubListOf(r *app.HubListResult) HubList {
	out := HubList{Server: san(r.Server), Space: san(r.Space), Chats: make([]HubChat, 0, len(r.Chats))}
	for _, c := range r.Chats {
		out.Chats = append(out.Chats, hubChatOf(c))
	}
	return out
}

func deliveryOf(l app.DeliveryLine) Delivery {
	d := l.Delivery
	used := make([]string, 0, len(d.Uses))
	for _, u := range d.Uses {
		used = append(used, san(u.By.Label()))
	}
	return Delivery{Space: san(l.Space), ID: san(d.ID), Tool: string(d.Tool), Account: san(d.Account), Mode: string(d.Mode),
		From: san(d.From.Label()), CreatedAt: rfc3339(d.CreatedAt), ExpiresAt: rfc3339(d.ExpiresAt), Keep: d.Keep,
		State: l.State, UsedBy: strings.Join(used, ", "), NoPassphrase: d.NoPassphrase()}
}

func deliveriesOf(list []app.DeliveryLine) []Delivery {
	out := make([]Delivery, 0, len(list))
	for _, l := range list {
		out = append(out, deliveryOf(l))
	}
	return out
}

// hubFailure son las líneas que acompañan a un fallo del servidor: si la
// comprobación del servidor falló, la lista entera (qué falta allí).
func hubFailure(err error) present.Lines {
	var cf *app.CheckFailed
	if errors.As(err, &cf) {
		return present.ServerChecks(&app.ServerCheckResult{Checks: cf.Checks})
	}
	return nil
}

// pullOutcome separa los comandos para continuar (resume) del resto, como
// importOutcome. De una conversación de otra persona del grupo (Fork) el
// comando es el de rama, y forkOf dice de quién es.
func (a *API) pullOutcome(res *app.PullResult) outcome {
	shown := *res
	shown.Installed = make([]app.PulledChat, len(res.Installed))
	out := outcome{resume: []string{}, forkOf: []string{}}
	for i, p := range res.Installed {
		by := ""
		if p.Fork {
			by = san(p.By.Label())
		}
		for _, h := range p.Resume {
			if l := present.ResumeLine(h.Cwd, h.Argv, h.Env, a.d.Shell); l != "" {
				out.resume = append(out.resume, l)
				out.forkOf = append(out.forkOf, by)
			}
		}
		p.Resume = nil
		shown.Installed[i] = p
	}
	out.lines = present.PullResult(&shown, a.d.Shell)
	return out
}
