package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"copysse/internal/domain"
)

// Los valores secretos de un paquete de extensiones no van en el índice:
// van en un solo archivo cifrado (secrets.age) con SecretVault, que se
// descifra solo si quien importa lo pide (--with-secrets).

type diskSecret struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type diskSecretSet struct {
	Format int `json:"format"`
	// Secrets son los valores de cada extensión, por su posición en el índice.
	Secrets map[string][]diskSecret `json:"secrets"`
}

// secretSet reúne los valores secretos de las cargas; nil si no hay.
func secretSet(ps []domain.ExtPayload) *diskSecretSet {
	set := &diskSecretSet{Format: extIndexFormat, Secrets: map[string][]diskSecret{}}
	for i, p := range ps {
		for _, s := range p.Secrets {
			k := strconv.Itoa(i)
			set.Secrets[k] = append(set.Secrets[k], diskSecret{Name: s.Name, Value: s.Value})
		}
	}
	if len(set.Secrets) == 0 {
		return nil
	}
	return set
}

// sealSecrets cifra los valores secretos de ps en dir/secrets.age y devuelve
// su ruta. SecretVault pide la frase de paso.
func (e *Extensions) sealSecrets(ctx context.Context, dir string, acc domain.Account, set *diskSecretSet) (string, error) {
	data, err := json.Marshal(set)
	if err != nil {
		return "", fmt.Errorf("serializar los secretos: %w", err)
	}
	p := domain.SecretPayload{Format: domain.SecretFormat, Tool: acc.Tool, Mode: domain.AuthCreds, Account: acc.Name,
		CreatedAt: e.now().UTC(), Data: string(data)}
	dst := filepath.Join(dir, extSecretsName)
	if err := e.d.Vault.Seal(ctx, dst, p); err != nil {
		return "", fmt.Errorf("cifrar los secretos de las extensiones: %w", err)
	}
	return dst, nil
}

// unsealSecrets descifra los secretos del paquete v y los pone en las cargas
// (la posición del índice es la de ps). Un paquete sin secrets.age no los
// trae: devuelve false.
func (e *Extensions) unsealSecrets(ctx context.Context, v BundleView, ps []domain.ExtPayload) (bool, error) {
	if !hasBundleFile(v.Manifest(), extSecretsName) {
		return false, nil
	}
	sp, err := e.d.Vault.Unseal(ctx, filepath.Join(v.Root(), extSecretsName))
	if err != nil {
		return true, fmt.Errorf("descifrar los secretos del paquete: %w", err)
	}
	var set diskSecretSet
	if err := json.Unmarshal([]byte(sp.Data), &set); err != nil || set.Format != extIndexFormat {
		return true, errors.New("los secretos del paquete no tienen un formato válido")
	}
	for k, list := range set.Secrets {
		i, err := strconv.Atoi(k)
		if err != nil || i < 0 || i >= len(ps) {
			return true, fmt.Errorf("los secretos del paquete señalan una extensión que no existe (%q)", k)
		}
		for _, s := range list {
			ps[i].Secrets = append(ps[i].Secrets, domain.SecretRef{Name: s.Name, Value: s.Value})
		}
	}
	return true, nil
}

func hasBundleFile(m Manifest, name string) bool {
	for _, f := range m.Files {
		if f.Path == name {
			return true
		}
	}
	return false
}

// scrubMCP sustituye por ${NOMBRE} los valores secretos que el adaptador
// haya dejado dentro de la configuración MCP de p (comando, argumentos,
// entorno, URL, cabeceras, extras). El contrato dice que los valores van
// solo en Secrets; esto es la red de seguridad para que ni el índice de un
// paquete ni el plan los lleven en claro. Trabaja sobre una copia: no toca
// la carga del adaptador. Los secretos de menos de 4 caracteres no se
// buscan (redactSecrets), para no destrozar el texto.
func scrubMCP(p *domain.ExtPayload) {
	if p.MCP == nil || len(p.Secrets) == 0 {
		return
	}
	red := func(s string) string { return redactSecrets(s, p.Secrets) }
	m := *p.MCP
	m.Command, m.Cwd, m.URL = red(m.Command), red(m.Cwd), red(m.URL)
	m.Args = append([]string(nil), m.Args...)
	for i := range m.Args {
		m.Args[i] = red(m.Args[i])
	}
	m.Env, m.Headers = redMap(m.Env, red), redMap(m.Headers, red)
	if m.Extra != nil {
		extra := make(map[string]any, len(m.Extra))
		for k, v := range m.Extra {
			if str, ok := v.(string); ok {
				v = red(str)
			}
			extra[k] = v
		}
		m.Extra = extra
	}
	p.MCP = &m
}

func redMap(in map[string]string, red func(string) string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = red(v)
	}
	return out
}
