package app

import (
	"os"

	"example.com/fake/internal/infra/fsx"
	"example.com/fake/internal/tools"
	"example.com/fake/internal/tools/claude"
	"example.com/fake/internal/ui"
)

func Run() {
	_ = os.Getpid()
	fsx.Apply()
	tools.Register()
	claude.New()
	ui.Start()
}
