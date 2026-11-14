package apptest_test

import (
	"copysse/internal/app"
	"copysse/internal/app/apptest"
)

// Los dobles cumplen los puertos de app (apptest no puede importar app).
var (
	_ app.AccountLayout = apptest.Layout{}
	_ app.ToolSource    = apptest.Source[app.Tool]{}
	_ app.AccountRepo   = (*apptest.Repo)(nil)
	_ app.Installer     = (*apptest.Installer)(nil)
	_ app.LocalHost     = apptest.Host{}
	_ app.TokenStore    = (*apptest.Tokens)(nil)
	_ app.SecretVault   = (*apptest.Vault)(nil)
	_ app.Confirmer     = (*apptest.Confirmer)(nil)
)
