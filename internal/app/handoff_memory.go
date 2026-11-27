package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/text"
)

// chatPackage es lo que trae un paquete de conversación, visto con una
// importación simulada (no escribe nada).
type chatPackage struct {
	sessions []string
	memory   memoryDiff
}

// memoryDiff es la memoria del proyecto que trae un paquete.
type memoryDiff struct {
	sha   string   // de lo que trae ("" = no trae memoria)
	dir   string   // carpeta de la memoria aquí
	lines int      // líneas que añadiría a los archivos que se fusionan
	files []string // archivos que crearía (relativos a dir)
}

func (m memoryDiff) news() bool { return m.lines > 0 || len(m.files) > 0 }

// peekChat simula importar pkg en tg (carpeta cwd): qué conversaciones trae
// y qué cambiaría su memoria aquí. Es genérico: la memoria es lo que el
// adaptador pone bajo su ImportItem de memoria.
func (h *Handoff) peekChat(ctx context.Context, tg Target, cwd, pkg string) (*chatPackage, error) {
	p := &peek{logs: h.d.Hub.d.Logs}
	req := ImportRequest{DestCwd: cwd, Force: true, WithMemory: true, DryRun: true}
	res, err := h.d.Hub.d.Sessions.ImportSessions(ctx, pkg, tg, req, p)
	if err != nil {
		return nil, err
	}
	if p.err != nil {
		return nil, p.err
	}
	out := &chatPackage{memory: p.mem}
	for _, s := range res.Preview.Manifest.Sessions {
		out.sessions = append(out.sessions, s.ID)
	}
	out.memory.newsFrom(res.Install)
	return out, nil
}

// peek es el Confirmer de la simulación: no escribe nada, así que todo vale;
// al revisar el plan (con el paquete aún abierto) mide la memoria.
type peek struct {
	logs LogStatter
	mem  memoryDiff
	err  error
}

func (*peek) Confirm(context.Context, domain.Confirmation) (bool, error) { return true, nil }

func (p *peek) Review(_ context.Context, pv Preview) error {
	if ip, ok := pv.(*ImportPreview); ok && ip.Plan != nil {
		p.mem, p.err = memoryOf(ip.Plan, p.logs)
	}
	return nil
}

// memoryOf es el sha256 de la memoria que trae el plan (ruta y sha256 de
// cada archivo) y su carpeta aquí.
func memoryOf(plan *ImportPlan, logs LogStatter) (memoryDiff, error) {
	var m memoryDiff
	for _, it := range plan.Summary.Items {
		if it.Kind == domain.ItemMemory && !it.Skipped && it.Dest != "" {
			m.dir = it.Dest
		}
	}
	if m.dir == "" {
		return m, nil
	}
	var parts []string
	for _, op := range plan.Install.Ops {
		dst, src, data := opFile(op)
		rel, ok := under(m.dir, dst)
		if !ok {
			continue
		}
		sum := sha256.Sum256(data)
		digest := hex.EncodeToString(sum[:])
		if src != "" {
			st, err := logs.LogStat(src)
			if err != nil {
				return m, fmt.Errorf("leer la memoria del paquete: %w", err)
			}
			digest = st.SHA
		}
		parts = append(parts, rel+"\x00"+digest)
	}
	sort.Strings(parts)
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	m.sha = hex.EncodeToString(sum[:])
	return m, nil
}

// opFile es el destino y el origen (archivo o datos) de una operación que
// escribe un archivo.
func opFile(op fsplan.Op) (dst, src string, data []byte) {
	switch o := op.(type) {
	case fsplan.Put:
		return o.Dst, o.Src, o.Data
	case fsplan.AppendMissingLines:
		return o.Dst, o.Src, o.Data
	}
	return "", "", nil
}

func under(dir, p string) (string, bool) {
	if p == "" {
		return "", false
	}
	rel, err := filepath.Rel(dir, p)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// newsFrom: lo que la simulación escribiría en la carpeta de la memoria.
func (m *memoryDiff) newsFrom(r *fsplan.Result) {
	if r == nil || m.dir == "" {
		return
	}
	for p, n := range r.Added {
		if _, ok := under(m.dir, p); ok {
			m.lines += n
		}
	}
	for _, p := range r.Written {
		if rel, ok := under(m.dir, p); ok && r.Added[p] == 0 {
			m.files = append(m.files, rel)
		}
	}
	sort.Strings(m.files)
}

// askMemory decide si la memoria que vuelve se trae. Si no trae nada nuevo
// respecto a la que se fue (o a la de aquí), sin preguntar. Si trae algo,
// es una confirmación de peligro propia (memory): se cargará en todas las
// conversaciones de este proyecto aquí, y un agente engañado allí podría
// haber dejado instrucciones. Un «no» trae el resto sin la memoria; sin
// respuesta (sin --accept memory), código 3 antes de escribir nada.
func askMemory(ctx context.Context, c Confirmer, pv *HandoffBackPreview, rec *domain.HandoffRecord, m memoryDiff) (string, error) {
	switch {
	case m.sha == "":
		return "", nil
	case m.sha == rec.MemorySHA || !m.news():
		return domain.MemoryUnchanged, nil
	}
	pv.Memory = &HandoffMemory{Dir: m.dir, Lines: m.lines, Files: m.files}
	ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmMemory, Danger: true, Text: memoryAsk(m)})
	if err != nil {
		return "", err
	}
	if ok {
		return domain.MemoryInstalled, nil
	}
	var nc *NeedsConfirmation
	if err := gated(c, pv, ErrCanceled); errors.As(err, &nc) {
		return "", err
	}
	return domain.MemorySkipped, nil
}

func memoryAsk(m memoryDiff) string {
	var what []string
	if m.lines > 0 {
		what = append(what, text.Pluralf(m.lines, "%d línea nueva", "%d líneas nuevas"))
	}
	if n := len(m.files); n > 0 {
		names := text.Trunc(text.Sanitize(strings.Join(m.files, ", ")), 160)
		what = append(what, text.Pluralf(n, "%d archivo nuevo", "%d archivos nuevos")+" ("+names+")")
	}
	return "La memoria del proyecto cambió en el servidor (" + strings.Join(what, " y ") + "). Se cargará en todas tus " +
		"conversaciones de este proyecto aquí: si el agente leyó allí algo malicioso, podría traer instrucciones. " +
		"¿Traerla? (si no, vuelve todo lo demás)"
}
