package hub

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Head devuelve HEAD y el índice cifrado al que apunta, comprobado contra
// el sha256 de HEAD antes de devolverlo (nadie descifra algo sin verificar).
func (c Client) Head(ctx context.Context, s domain.Server, space string) (domain.HubHead, []byte, error) {
	if err := domain.ValidStoreSpace(space); err != nil {
		return domain.HubHead{}, nil, err
	}
	out, err := c.small(ctx, s, "head", []string{space}, nil, maxIndex)
	if err != nil {
		return domain.HubHead{}, nil, err
	}
	return parseHead(out)
}

func parseHead(out []byte) (domain.HubHead, []byte, error) {
	line, rest, ok := bytes.Cut(out, []byte("\n"))
	if !ok {
		return domain.HubHead{}, nil, fmt.Errorf("%w: respuesta de HEAD incompleta", app.ErrIntegrity)
	}
	revText, sha, _ := strings.Cut(string(line), " ")
	rev, err := strconv.Atoi(revText)
	if err != nil || rev < 0 {
		return domain.HubHead{}, nil, fmt.Errorf("%w: HEAD no tiene una revisión válida", app.ErrIntegrity)
	}
	if rev == 0 {
		return domain.HubHead{}, nil, nil
	}
	if !domain.ValidObject(sha) {
		return domain.HubHead{}, nil, fmt.Errorf("%w: HEAD no tiene un sha256 válido", app.ErrIntegrity)
	}
	if got := sum(rest); got != sha {
		return domain.HubHead{}, nil, fmt.Errorf("%w: el índice %d no coincide con su sha256", app.ErrIntegrity, rev)
	}
	return domain.HubHead{Rev: rev, SHA: sha}, rest, nil
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// objectFile es el archivo de un objeto: <sha>.age o, sin cifrar, <sha>.copysse.
func objectFile(sha string, plain bool) string {
	if plain {
		return sha + ".copysse"
	}
	return sha + ".age"
}

// FetchObjects descarga los objetos a dir (objectFile) en una sola llamada
// ssh. Cada uno tiene que llegar con el tamaño que fija el índice (entre
// todos, como mucho maxFetch) y se escribe en un temporal; solo pasa a su
// nombre si su sha256 coincide: un objeto cambiado en el servidor nunca
// llega a descifrarse.
func (c Client) FetchObjects(ctx context.Context, s domain.Server, space string, objs []app.HubObject, dir string) error {
	if err := domain.ValidStoreSpace(space); err != nil {
		return err
	}
	want, err := wantedObjects(objs)
	if err != nil || len(want) == 0 {
		return err
	}
	names := make([]string, 0, len(want))
	plain := map[string]bool{}
	for _, o := range objs {
		plain[o.Name] = o.Plain
		names = append(names, strings.TrimSuffix(objectFile(o.Name, o.Plain), ".age"))
	}
	fw := &frameWriter{dir: dir, want: want, plain: plain}
	for part := range slices.Chunk(names, fetchBatch) {
		if err = c.call(ctx, s, "fetch", append([]string{space}, part...), nil, fw); err != nil {
			break
		}
	}
	if cerr := fw.close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if len(fw.done) != len(want) {
		return fmt.Errorf("%w: el servidor no envió todos los objetos", app.ErrIntegrity)
	}
	return nil
}

// fetchBatch: cuántos objetos se piden en cada orden, para que quepan en su
// línea también en Windows (compact).
const fetchBatch = 100

// wantedObjects valida los nombres y los tamaños esperados (sin repetir
// objetos) y el total.
func wantedObjects(objs []app.HubObject) (map[string]int64, error) {
	want := map[string]int64{}
	var total int64
	for _, o := range objs {
		if !domain.ValidObject(o.Name) {
			return nil, fmt.Errorf("objeto no válido: %q", o.Name)
		}
		if _, dup := want[o.Name]; dup {
			return nil, fmt.Errorf("objeto repetido: %s", o.Name)
		}
		if o.Size <= 0 || o.Size > maxObject {
			return nil, fmt.Errorf("%w: el índice da al objeto %s… un tamaño no válido (%d)", app.ErrIntegrity, o.Name[:12], o.Size)
		}
		if total += o.Size; total > maxFetch {
			return nil, fmt.Errorf("%w: lo que hay que bajar pasa de %d GiB; trae menos conversaciones de una vez",
				app.ErrUsage, maxFetch>>30)
		}
		want[o.Name] = o.Size
	}
	return want, nil
}
