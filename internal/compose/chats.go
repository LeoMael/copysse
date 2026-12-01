package compose

import (
	"crypto/rand"
	"encoding/hex"

	"copysse/internal/app"
	"copysse/internal/infra/handoff"
	"copysse/internal/infra/hubstate"
	"copysse/internal/infra/serverrepo"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/trash"
)

// wireChats construye la gestión de las conversaciones de este equipo. Del
// servidor solo usa lo que ya está guardado aquí.
func (g *Graph) wireChats(in *infra) (err error) {
	g.Chats, err = app.NewChats(app.ChatsDeps{Tools: in.reg, Accounts: g.Resolver, Procs: sys.Processes{},
		Records: handoff.Records{}, Here: handoff.Space{}, Servers: serverrepo.Repo{}, Keys: hubstate.Store{},
		State: hubstate.Store{}, Trash: trash.Store{}, Rand: rand8})
	return err
}

// rand8 son 8 cifras hexadecimales aleatorias.
func rand8() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
