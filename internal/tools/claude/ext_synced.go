package claude

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"

	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// maxManifestBytes limita el manifest.json de un bucket de skills synced.
const maxManifestBytes = 4 << 20

// syncedManifest es lo que interesa de skills/synced/<bucket>/manifest.json.
type syncedManifest struct {
	LastUpdated float64 `json:"lastUpdated"`
	Skills      []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		UpdatedAt   string `json:"updatedAt"`
	} `json:"skills"`
}

type syncedBucket struct {
	dir string
	man syncedManifest
}

// synced lista las skills de la caché de claude.ai (skills/synced/<bucket>/)
// leyendo solo cada manifest.json: son informativas (TransferInfo) y nunca
// se leen sus carpetas. Si varias cuentas de claude.ai traen la misma, sale
// la del bucket más reciente. No se sabe cuál es el bucket activo sin leer
// el estado de la sesión (identificadores de organización), así que no se
// marca ninguno.
func (s *scanner) synced() []domain.Extension {
	buckets := s.syncedBuckets()
	sort.SliceStable(buckets, func(i, j int) bool { return buckets[i].man.LastUpdated > buckets[j].man.LastUpdated })
	var out []domain.Extension
	seen := map[string]bool{}
	for _, b := range buckets {
		for _, sk := range b.man.Skills {
			if err := extkit.ValidName(sk.Name); err != nil {
				s.warn(domain.WarnNotIncluded, "se omite la skill synced %q: %v", sk.Name, err)
				continue
			}
			key := domain.ExtKey(domain.ExtSkill, sk.Name)
			if seen[key] || !s.wants(domain.ExtSkill, sk.Name) {
				continue
			}
			seen[key] = true
			out = append(out, s.syncedRow(b.dir, sk.Name, sk.Description, sk.UpdatedAt))
		}
	}
	return out
}

func (s *scanner) syncedRow(bucket, name, desc, updated string) domain.Extension {
	e := s.base.newExt(domain.ExtSkill, name, filepath.Join(bucket, name))
	e.Origin = domain.OriginSynced
	e.Transfer = domain.TransferInfo
	e.Description = desc
	e.Version = updated
	e.Warnings = []domain.Warning{{Code: domain.WarnInfoOnly,
		Text: fmt.Sprintf("la skill %q viene de claude.ai: aparece sola al iniciar sesión con esa cuenta y no se copia", name)}}
	return e
}

// syncedBuckets lee el manifest.json de cada carpeta de skills/synced.
func (s *scanner) syncedBuckets() []syncedBucket {
	root := filepath.Join(s.base.skillsDir(), syncedDirName)
	var out []syncedBucket
	for _, e := range s.readDirOpt(root) {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		data, err := extfs.ReadLimited(filepath.Join(dir, "manifest.json"), maxManifestBytes)
		if err != nil {
			s.warn(domain.WarnPartial, "no pude leer el manifest de %s: %v", e.Name(), err)
			continue
		}
		var m syncedManifest
		if err := json.Unmarshal(data, &m); err != nil {
			s.warn(domain.WarnPartial, "el manifest de %s no es JSON válido: %v", e.Name(), err)
			continue
		}
		out = append(out, syncedBucket{dir: dir, man: m})
	}
	return out
}
