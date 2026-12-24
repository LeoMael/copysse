package app

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
)

// Un workspace sin cifrar guarda lo mismo que uno con frase, pero tal cual: el
// índice en JSON y los paquetes .copysse. Aquí está todo lo que cambia; el
// resto de Hub no distingue. Nada lo autentica: el sha256 de cada objeto sale
// del índice, y quien pueda escribir en el servidor puede cambiar los dos.

// encode serializa el índice del espacio, cifrado si lleva frase.
func (h *Hub) encode(v *view, idx *domain.HubIndex) ([]byte, error) {
	if v.plain {
		return json.Marshal(idx)
	}
	return encodeIndex(h.d.Cipher, v.identity, v.recipient, idx)
}

// decode lee y valida el índice del espacio.
func (h *Hub) decode(v *view, data []byte) (*domain.HubIndex, error) {
	if !v.plain {
		return decodeIndex(h.d.Cipher, v.identity, data)
	}
	idx := &domain.HubIndex{}
	if err := json.Unmarshal(data, idx); err != nil {
		return nil, integrityError("el índice del servidor no es válido")
	}
	return idx, checkIndex(idx)
}

// seal prepara en dir el paquete src como objeto del espacio: su sha256, su
// tamaño y dónde quedó.
func (h *Hub) seal(v *view, src, dir string) (sha string, size int64, path string, err error) {
	ext := ".age"
	if v.plain {
		ext = BundleExt
		sha, size, err = h.d.Objects.StoreFile(src, dir)
	} else {
		sha, size, err = h.d.Objects.SealFile(v.recipient, src, dir)
	}
	return sha, size, filepath.Join(dir, sha+ext), err
}

// unseal deja en claro el objeto obj, ya bajado y comprobado en dir, y dice
// dónde: en dst o, si no iba cifrado, donde está.
func (h *Hub) unseal(v *view, obj, dir, dst string) (string, error) {
	if v.plain {
		return filepath.Join(dir, obj+BundleExt), nil
	}
	return dst, h.d.Objects.OpenFile(v.identity, filepath.Join(dir, obj+".age"), dst)
}

// fetch baja los objetos del espacio a dir.
func (h *Hub) fetch(ctx context.Context, v *view, objs []HubObject, dir string) error {
	if v.plain {
		for i := range objs {
			objs[i].Plain = true
		}
	}
	return h.d.Reader.FetchObjects(ctx, v.srv, v.space, objs, dir)
}

// plainCommit pone a los objetos de cm el nombre que tienen en un workspace sin
// cifrar; el resto de Hub los llama siempre <sha256>.age.
func plainCommit(cm HubCommit) HubCommit {
	rename := func(name string) string { return strings.TrimSuffix(name, ".age") + BundleExt }
	objs := make([]HubUpload, 0, len(cm.Objects))
	for _, o := range cm.Objects {
		objs = append(objs, HubUpload{Name: rename(o.Name), Path: o.Path})
	}
	drop := make([]string, 0, len(cm.Drop))
	for _, d := range cm.Drop {
		if strings.HasPrefix(d, "objects/") {
			d = rename(d)
		}
		drop = append(drop, d)
	}
	cm.Objects, cm.Drop, cm.PlainIndex = objs, drop, true
	return cm
}

// plainRisk es lo que hay que saber antes de dejar algo sin cifrar.
const plainRisk = "cualquiera que entre en esa cuenta del servidor, y quien administra la máquina, podrá leer las " +
	"conversaciones enteras: código, rutas, la memoria del proyecto y lo que pegaste en ellas"

// plainAsks es la confirmación de la primera subida desde este equipo a un
// workspace sin cifrar.
func plainAsks(v *view) []domain.Confirmation {
	if !v.plain || v.plainOK {
		return nil
	}
	return []domain.Confirmation{{ID: domain.ConfirmPlainSpace, Danger: true, Text: fmt.Sprintf(
		"El workspace %s de %s va SIN CIFRAR: %s. ¿Subir así desde este equipo?", v.space, v.srv.Name, plainRisk)}}
}

// askPlain pregunta asks (con plainAsks, si toca) y, aceptadas, anota que aquí
// ya se puede subir a este workspace sin cifrar.
func (h *Hub) askPlain(ctx context.Context, c Confirmer, v *view, pv Preview, asks []domain.Confirmation) error {
	if err := gateAsk(ctx, c, pv, asks...); err != nil {
		return err
	}
	return h.acceptPlain(ctx, v)
}

// acceptPlain anota que aquí ya se aceptó.
func (h *Hub) acceptPlain(ctx context.Context, v *view) error {
	if !v.plain || v.plainOK {
		return nil
	}
	v.plainOK = true
	return h.memo(ctx, v.srv, func(m *domain.WorkspaceMemo) {
		s := m.Known[v.space]
		s.PlainOK = true
		m.Known[v.space] = s
	})
}

// plainWarnings avisa al bajar n cosas de un sitio sin cifrar.
func plainWarnings(v *view, n int) []domain.Warning {
	if !v.plain || n == 0 {
		return nil
	}
	return []domain.Warning{unverifiedWarning("El workspace " + v.space)}
}

func unverifiedWarning(what string) domain.Warning {
	return domain.Warning{Code: domain.WarnPlainUnverified, Text: what + " va sin cifrar: nada prueba quién dejó lo que hay ni que " +
		"no lo cambiaran en el servidor. Si es una conversación, tu agente la leerá al seguirla: revísalo si no te fías del servidor."}
}
