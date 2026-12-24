package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// Use es un equipo que instaló una entrega.
type Use struct {
	By string `json:"by"`
	At string `json:"at"`
}

// Delivery es una entrega de cuenta del registro (nunca el secreto).
type Delivery struct {
	ID        string `json:"id"`
	Tool      string `json:"tool"`
	Account   string `json:"account"`
	Mode      string `json:"mode"`
	From      string `json:"from"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
	Keep      bool   `json:"keep"`
	// Passphrase: lleva frase de entrega (false: se subió sin ella).
	Passphrase bool   `json:"passphrase"`
	State      string `json:"state,omitempty"`
	Space      string `json:"space,omitempty"` // el workspace donde está
	Uses       []Use  `json:"uses"`
}

func delivery(d domain.HubDelivery, state string) Delivery {
	out := Delivery{ID: d.ID, Tool: string(d.Tool), Account: san(d.Account), Mode: string(d.Mode), From: san(d.From.Label()),
		CreatedAt: stamp(d.CreatedAt), ExpiresAt: stamp(d.ExpiresAt), Keep: d.Keep, Passphrase: !d.NoPassphrase(), State: state,
		Uses: []Use{}}
	for _, u := range d.Uses {
		out.Uses = append(out.Uses, Use{By: san(u.By.Label()), At: stamp(u.At)})
	}
	return out
}

func deliveryOf(l app.DeliveryLine) Delivery {
	d := delivery(l.Delivery, l.State)
	d.Space = l.Space
	return d
}

// AccountsData es `server ls --accounts` y `server account ls`.
type AccountsData struct {
	Server   string     `json:"server"`
	Accounts []Delivery `json:"accounts"`
}

// Accounts traduce Hub.Deliveries.
func Accounts(server string, list []app.DeliveryLine) AccountsData {
	out := AccountsData{Server: server, Accounts: []Delivery{}}
	for _, l := range list {
		out.Accounts = append(out.Accounts, deliveryOf(l))
	}
	return out
}

// AccountRemoveData es `server account rm`.
type AccountRemoveData struct {
	Server  string   `json:"server"`
	Rev     int      `json:"rev"`
	Removed Delivery `json:"removed"`
	DryRun  bool     `json:"dry_run,omitempty"`
}

// AccountRemove traduce Hub.RemoveDelivery.
func AccountRemove(r *app.AccountRemoveResult) AccountRemoveData {
	return AccountRemoveData{Server: r.Server, Rev: r.Rev, Removed: deliveryOf(r.Delivery), DryRun: r.DryRun}
}

// AccountPushData es `push --account`.
type AccountPushData struct {
	Server   string   `json:"server"`
	Rev      int      `json:"rev"`
	Delivery Delivery `json:"delivery"`
}

// AccountPush traduce Hub.PushAccount.
func AccountPush(r *app.AccountPushResult) AccountPushData {
	return AccountPushData{Server: r.Server, Rev: r.Rev, Delivery: delivery(r.Delivery, domain.DeliveryPending)}
}

// AccountPullData es `pull --account`.
type AccountPullData struct {
	Server    string   `json:"server"`
	Rev       int      `json:"rev"`
	Delivery  Delivery `json:"delivery"`
	Installed string   `json:"installed_in"` // cuenta local
	Command   string   `json:"command,omitempty"`
}

// AccountPull traduce Hub.PullAccount.
func AccountPull(r *app.AccountPullResult) AccountPullData {
	state := domain.DeliveryConsumed
	if r.Delivery.Keep {
		state = domain.DeliveryPending
	}
	d := AccountPullData{Server: r.Server, Rev: r.Rev, Delivery: delivery(r.Delivery, state)}
	if r.Install != nil && r.Install.Preview != nil {
		d.Installed, d.Command = r.Install.Preview.Account.Name, r.Install.Preview.Account.Launcher()
	}
	return d
}
