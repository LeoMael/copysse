package claude

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
)

// keychainStore es una entrada del Llavero (genérica: servicio + cuenta).
type keychainStore struct {
	k keychain
	t keychainTarget
}

func (s keychainStore) location() Location {
	return Location{Kind: KindKeychain, Service: s.t.Service, Account: s.t.Account, Source: s.t.Source, Exists: s.t.Exists}
}

func (s keychainStore) backupName() string {
	return "claude-llavero-" + safeBase(s.t.Service) + ".json"
}

// load lee la contraseña de la entrada con `find-generic-password -w`.
func (s keychainStore) load(ctx context.Context) ([]byte, error) {
	args := []string{"find-generic-password", "-s", s.t.Service}
	if s.t.Account != "" {
		args = append(args, "-a", s.t.Account)
	}
	out, stderr, code, err := s.k.run(ctx, nil, append(args, "-w")...)
	if err != nil {
		return nil, err
	}
	switch code {
	case 0:
	case errSecItemNotFound:
		return nil, errNoCreds
	default:
		return nil, fmt.Errorf("`security find-generic-password` terminó con código %d: %s", code, brief(stderr))
	}
	out = bytes.TrimSuffix(out, []byte("\n"))
	// Si la contraseña no es texto imprimible, `security -w` la muestra en
	// hexadecimal.
	if !json.Valid(out) {
		if dec, err := hex.DecodeString(string(out)); err == nil && json.Valid(dec) {
			out = dec
		}
	}
	return out, nil
}

// save crea o actualiza (-U) la entrada sin pasar el secreto por argv y
// comprueba el resultado releyéndolo.
func (s keychainStore) save(ctx context.Context, data []byte) error {
	line, err := s.addLine(data)
	if err != nil {
		return err
	}
	// La salida de `security -i` no se muestra: podría repetir la orden.
	_, _, code, err := s.k.run(ctx, []byte(line), "-i")
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("`security -i` terminó con código %d", code)
	}
	if s.t.Account == "" {
		s.t.Account = currentUser()
	}
	got, err := s.load(ctx)
	if err != nil {
		return fmt.Errorf("no se pudo releer la entrada escrita: %w", err)
	}
	if !bytes.Equal(got, data) {
		return errors.New("el Llavero no guardó lo esperado al releerlo")
	}
	return nil
}

// addLine es la orden `add-generic-password` para stdin de `security -i`.
func (s keychainStore) addLine(data []byte) (string, error) {
	acct := s.t.Account
	if acct == "" {
		acct = currentUser()
	}
	if acct == "" {
		return "", errors.New("no sé el nombre de usuario para la cuenta de la entrada del Llavero")
	}
	qa, err := securityQuote(acct)
	if err != nil {
		return "", err
	}
	qs, err := securityQuote(s.t.Service)
	if err != nil {
		return "", err
	}
	line := "add-generic-password -U -a " + qa + " -s " + qs + " -X " + hex.EncodeToString(data) + "\n"
	if len(line) > s.k.lineMax {
		return "", fmt.Errorf("las credenciales ocupan demasiado para pasarlas por stdin a `security -i` (%d bytes; máximo %d) "+
			"y no se pasan por argv para que no se vean con `ps`", len(line), s.k.lineMax)
	}
	return line, nil
}

// currentUser es la cuenta que se pone en una entrada nueva ($USER, como
// parece hacer Claude Code; EXPERIMENTAL).
func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	return ""
}
