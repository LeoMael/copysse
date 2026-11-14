package present

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/text"
)

// shArg es s saneado y citado para sh si hace falta.
func shArg(s string) string { return text.QuoteSh(san(s)) }

// SessionExportCLI es la orden `copysse session export` equivalente a req en
// tg (la TUI la muestra junto a cada exportación).
func SessionExportCLI(tg app.Target, req app.ExportRequest) string {
	var b strings.Builder
	b.WriteString("copysse session export")
	for _, id := range req.IDs {
		b.WriteString(" " + shArg(id))
	}
	if req.ProjectCwd != "" {
		b.WriteString(" --project " + shArg(req.ProjectCwd))
	}
	if req.WithMemory {
		b.WriteString(" --with-memory")
	}
	if req.WithCheckpoints {
		b.WriteString(" --with-checkpoints")
	}
	if out := strings.TrimSpace(req.Output); out != "" {
		b.WriteString(" -o " + shArg(out))
	}
	b.WriteString(CLIFlags(tg.Tool, tg.Account))
	return b.String()
}

// SessionImportCLI es la orden `copysse session import` equivalente a
// importar path con req en tg.
func SessionImportCLI(path string, tg app.Target, req app.ImportRequest) string {
	var b strings.Builder
	b.WriteString("copysse session import " + shArg(path))
	if req.DestCwd != "" {
		b.WriteString(" --cwd " + shArg(req.DestCwd))
	}
	b.WriteString(CLIFlags(tg.Tool, tg.Account))
	flags := []struct {
		on   bool
		name string
	}{{req.WithMemory, " --with-memory"}, {req.WithCheckpoints, " --with-checkpoints"},
		{req.NoRewrite, " --no-rewrite"}, {req.Force, " --force"}, {req.DryRun, " --dry-run"}}
	for _, f := range flags {
		if f.on {
			b.WriteString(f.name)
		}
	}
	return b.String()
}
