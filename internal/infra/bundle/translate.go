package bundle

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Claves de domain.Session.Extra que el formato en disco guarda en campos
// propios. Los adaptadores las usan para conservar esos datos.
const (
	// ExtraCwds son todas las carpetas de la sesión, separadas por '\n'
	// (Session.Cwd es la primera).
	ExtraCwds = "cwds"
	// ExtraAccountUUID es la cuenta de la herramienta que escribió la sesión.
	ExtraAccountUUID = domain.ExtraAccountUUID
	// ExtraProjectDir es el nombre de la carpeta de proyecto en el origen
	// (project.encoded). Se toma de la primera sesión al escribir y se copia
	// en todas al leer.
	ExtraProjectDir = "project_dir"
)

// toDisk traduce el manifiesto de la app al formato en disco (sin Files).
func toDisk(m app.Manifest) diskManifest {
	d := diskManifest{
		Format: m.Format, CopysseVer: m.CopysseVersion, CreatedAt: m.CreatedAt,
		Source: diskSource{OS: m.Source.OS, Hostname: m.Source.Hostname, Home: m.Source.Home},
		Tool:   string(m.Tool), ToolVersion: m.ToolVersion,
		Project:    diskProject{Cwd: m.Project.Cwd, Root: m.Project.Root, Git: gitToDisk(m.Project.Git)},
		Sessions:   make([]diskSession, 0, len(m.Sessions)),
		WithMemory: m.WithMemory, WithCheckpts: m.WithCheckpoints, Kind: m.Kind,
	}
	if len(m.Sessions) > 0 {
		d.Project.Encoded = m.Sessions[0].Extra[ExtraProjectDir]
	}
	for _, s := range m.Sessions {
		d.Sessions = append(d.Sessions, sessionToDisk(s))
	}
	return d
}

func gitToDisk(g *domain.GitInfo) *diskGit {
	if g == nil {
		return nil
	}
	return &diskGit{IsRepo: true, Root: g.Root, TopLevel: g.TopLevel, Remote: g.Remote,
		Branch: g.Branch, Head: g.Head, Dirty: g.Dirty, Unpushed: g.Unpushed}
}

func sessionToDisk(s domain.Session) diskSession {
	d := diskSession{ID: s.ID, Title: s.Title, FirstPrompt: s.FirstPrompt, Size: s.Size,
		Versions: s.Versions, AccountUUID: s.Extra[ExtraAccountUUID]}
	if c := s.Extra[ExtraCwds]; c != "" {
		d.Cwds = strings.Split(c, "\n")
	} else if s.Cwd != "" {
		d.Cwds = []string{s.Cwd}
	}
	return d
}

// fromDisk traduce el manifiesto leído del paquete al de la app.
func fromDisk(d diskManifest) app.Manifest {
	m := app.Manifest{
		Format: d.Format, CopysseVersion: d.CopysseVer, CreatedAt: d.CreatedAt,
		Source: app.SourceHost{OS: d.Source.OS, Hostname: d.Source.Hostname, Home: d.Source.Home},
		Tool:   domain.ToolID(d.Tool), ToolVersion: d.ToolVersion,
		Project:    domain.Project{Cwd: d.Project.Cwd, Root: d.Project.Root, Git: gitFromDisk(d.Project.Git)},
		WithMemory: d.WithMemory, WithCheckpoints: d.WithCheckpts, Kind: d.Kind,
	}
	for _, s := range d.Sessions {
		m.Sessions = append(m.Sessions, sessionFromDisk(s, m.Tool, d.Project.Encoded))
	}
	m.Files = filesFromDisk(d.Files)
	return m
}

func filesFromDisk(files []diskFile) []app.BundleFile {
	var out []app.BundleFile
	for _, f := range files {
		out = append(out, app.BundleFile{Path: f.Path, Size: f.Size, SHA256: f.SHA256, Mode: f.Mode})
	}
	return out
}

func gitFromDisk(g *diskGit) *domain.GitInfo {
	if g == nil || !g.IsRepo {
		return nil
	}
	return &domain.GitInfo{Root: g.Root, TopLevel: g.TopLevel, Remote: g.Remote,
		Branch: g.Branch, Head: g.Head, Dirty: g.Dirty, Unpushed: g.Unpushed}
}

func sessionFromDisk(d diskSession, tool domain.ToolID, encoded string) domain.Session {
	s := domain.Session{Tool: tool, ID: d.ID, Title: d.Title, FirstPrompt: d.FirstPrompt,
		Size: d.Size, Versions: d.Versions}
	extra := map[string]string{}
	if len(d.Cwds) > 0 {
		s.Cwd = d.Cwds[0]
		extra[ExtraCwds] = strings.Join(d.Cwds, "\n")
	}
	if d.AccountUUID != "" {
		extra[ExtraAccountUUID] = d.AccountUUID
	}
	if encoded != "" {
		extra[ExtraProjectDir] = encoded
	}
	if len(extra) > 0 {
		s.Extra = extra
	}
	return s
}
