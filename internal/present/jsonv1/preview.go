package jsonv1

import "copysse/internal/app"

// Preview es la vista previa de una orden que espera confirmación
// (código 3). Kind dice qué campos trae.
type Preview struct {
	Kind     string     `json:"kind"`
	Server   string     `json:"server,omitempty"`
	Target   string     `json:"target,omitempty"`
	Space    string     `json:"space,omitempty"`
	Chats    []ChatLine `json:"chats,omitempty"`
	Other    []ChatLine `json:"other,omitempty"` // más nuevas en el otro lado: no se tocan
	Delivery *Delivery  `json:"delivery,omitempty"`
	Account  string     `json:"account,omitempty"`
	Purge    bool       `json:"purge,omitempty"`
	Command  string     `json:"command,omitempty"`
	User     string     `json:"user,omitempty"`
	Key      string     `json:"key,omitempty"`
	NewKey   bool       `json:"create_key,omitempty"`
	Sudo     string     `json:"sudo,omitempty"`
	Warnings []Warning  `json:"warnings,omitempty"`
}

// PreviewOf traduce las vistas previas del servidor (nil si no es una).
func PreviewOf(p app.Preview) *Preview {
	switch v := p.(type) {
	case *app.HubPushPreview:
		return &Preview{Kind: "push", Server: v.Server.Name, Space: v.Space, Chats: lines(v.Chats), Other: lines(v.Behind)}
	case *app.HubPullPreview:
		return &Preview{Kind: "pull", Server: v.Server.Name, Space: v.Space, Chats: lines(v.Chats), Other: lines(v.LocalNewer),
			Warnings: skipWarnings(v.Skipped)}
	case *app.HubAccountPreview:
		return accountPreview(v)
	case *app.ServerPreview:
		return &Preview{Kind: "server_rm", Server: v.Server.Name, Target: v.Server.Target, Purge: v.Purge}
	case *app.ServerSetupPreview:
		out := &Preview{Kind: "server_setup", Target: v.Target, Server: v.Admin, User: v.User, Command: san(v.Command),
			NewKey: v.CreateKey, Sudo: v.Sudo}
		if v.Key != nil {
			out.Key = v.Key.Path
		}
		return out
	}
	return nil
}

func accountPreview(v *app.HubAccountPreview) *Preview {
	out := &Preview{Kind: string(v.Action), Server: v.Server.Name, Space: v.Space, Account: v.Account.Name,
		Warnings: Warnings(v.Warnings)}
	if v.Delivery != nil {
		d := delivery(*v.Delivery, "")
		out.Delivery = &d
	}
	return out
}
