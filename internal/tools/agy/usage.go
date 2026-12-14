package agy

// Lo que le queda a una cuenta, preguntado en vivo con `agy -p "/usage"`
// (app.UsageProber). agy no lo guarda en disco: hay que preguntar, con la
// sesión de la cuenta (0 turnos, 0 tokens). La consulta corre en una carpeta
// temporal privada con una copia de la llave de la cuenta, que se borra al
// terminar: no deja en la carpeta real de la cuenta ni logs, ni índices, ni
// historial.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// UsageScratchPrefix es el prefijo de sus carpetas temporales (las barre
// compose.SweepScratch si el proceso muere sin borrarlas).
const UsageScratchPrefix = "copysse-agy-usage-"

// minUsageVersion es la primera versión de agy con `/usage` como orden: en
// una anterior podría llegar al modelo como mensaje.
var minUsageVersion = [3]int{1, 5, 21}

const usageTimeout = 60 * time.Second

// ProbeUsage pregunta a agy cuánto le queda a la cuenta.
func (t *Tool) ProbeUsage(ctx context.Context, acc domain.Account) (domain.Usage, error) {
	if err := t.usageSupported(ctx); err != nil {
		return domain.Usage{}, err
	}
	dir, done, err := sys.TempWorkDir(UsageScratchPrefix)
	if err != nil {
		return domain.Usage{}, fmt.Errorf("carpeta temporal: %w", err)
	}
	defer func() { _ = done() }()
	cmd, err := t.usageCmd(acc, dir)
	if err != nil {
		return domain.Usage{}, err
	}
	out, err := t.Runner.Run(ctx, cmd)
	if err != nil {
		return domain.Usage{}, fmt.Errorf("preguntar a agy: %w", err)
	}
	if out.ExitCode != 0 {
		return domain.Usage{}, fmt.Errorf("agy terminó con el código %d al preguntar lo que queda", out.ExitCode)
	}
	return parseUsage(out.Stdout, time.Now())
}

// usageSupported exige una versión de agy con `/usage`.
func (t *Tool) usageSupported(ctx context.Context) error {
	v, ok := t.Detect(ctx)
	if !ok {
		return errors.New("agy no está instalado o no responde")
	}
	if !versionAtLeast(v, minUsageVersion) {
		return fmt.Errorf("Antigravity %s no sabe decir lo que queda: hace falta la 1.5.21 o posterior", v)
	}
	return nil
}

// usageCmd prepara la orden en dir: una carpeta de datos propia (gemini/)
// con la llave de la cuenta copiada, si la tiene en archivo (la principal
// usa el llavero del sistema), y una carpeta de trabajo vacía (work/).
func (t *Tool) usageCmd(acc domain.Account, dir string) (sys.Cmd, error) {
	gem, work := filepath.Join(dir, "gemini"), filepath.Join(dir, "work")
	if err := os.MkdirAll(filepath.Join(gem, "antigravity-cli"), 0o700); err != nil {
		return sys.Cmd{}, err
	}
	if err := os.MkdirAll(work, 0o700); err != nil {
		return sys.Cmd{}, err
	}
	hasFile, err := copyLogin(acc.Home, gem)
	if err != nil {
		return sys.Cmd{}, err
	}
	if !hasFile && !acc.IsMain() {
		return sys.Cmd{}, errors.New("la cuenta no tiene sesión iniciada en agy")
	}
	launch := t.AccountLaunch(acc)
	env := append([]string{"NO_COLOR=1", "AGY_CLI_DISABLE_AUTO_UPDATE=true"}, launch.Env...)
	if hasFile {
		env = append(env, ForceFileEnv+"=1")
	}
	bin := t.Bin
	if bin == "" {
		bin = "agy"
	}
	return sys.Cmd{Bin: bin, Args: []string{"--gemini_dir=" + gem, "--output-format", "json", "-p", "/usage"},
		Env: env, Unset: append(launch.Unset, GeminiDirEnv), Dir: work, Timeout: usageTimeout}, nil
}

// copyLogin copia a gem la llave y los ajustes de inicio de sesión de la
// cuenta (home/antigravity-cli). Devuelve si había llave en archivo.
func copyLogin(home, gem string) (bool, error) {
	if home == "" {
		return false, nil
	}
	has := false
	for _, name := range []string{tokenFile, "settings.json"} {
		ok, err := copyPrivate(filepath.Join(home, "antigravity-cli", name), filepath.Join(gem, "antigravity-cli", name))
		if err != nil {
			return false, fmt.Errorf("copiar %s: %w", name, err)
		}
		has = has || (ok && name == tokenFile)
	}
	return has, nil
}

// copyPrivate copia src a dst (0600) si src es un archivo normal pequeño;
// false si no existe.
func copyPrivate(src, dst string) (bool, error) {
	fi, err := os.Lstat(src)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > 1<<20 {
		return false, errors.New("no es un archivo normal")
	}
	in, err := os.Open(src)
	if err != nil {
		return false, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return false, err
	}
	_, err = io.Copy(out, io.LimitReader(in, 1<<20))
	return true, errors.Join(err, out.Close())
}

// versionAtLeast compara "1.5.30" con min (lo que no se entiende, no llega).
func versionAtLeast(v string, min [3]int) bool {
	parts := strings.SplitN(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".", 3)
	for i := 0; i < 3; i++ {
		n := 0
		if i < len(parts) {
			digits := strings.TrimRightFunc(parts[i], func(r rune) bool { return r < '0' || r > '9' })
			var err error
			if n, err = strconv.Atoi(digits); err != nil {
				return false
			}
		}
		if n != min[i] {
			return n > min[i]
		}
	}
	return true
}
