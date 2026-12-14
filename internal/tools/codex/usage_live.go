package codex

// Lo que le queda a una cuenta, preguntado en vivo (app.UsageProber) a
// `codex app-server`, el mismo servidor que usan las extensiones de Codex:
// initialize y account/rateLimits/read por JSON-RPC (una línea por mensaje).
// No abre conversaciones ni gasta turnos. Corre con el CODEX_HOME real de la
// cuenta: si Codex tiene que renovar la sesión, la guarda donde la espera
// (una copia temporal la renovaría y dejaría inválida la de la cuenta).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

const (
	probeTimeout = 45 * time.Second
	// maxProbeLine es lo más largo que se acepta de una línea del servidor.
	maxProbeLine = 1 << 20
	rateLimitsID = 2
)

// probeMessages son lo que se le dice a app-server, en orden.
var probeMessages = []string{
	`{"id":1,"method":"initialize","params":{"clientInfo":{"name":"copysse","version":"1"}}}`,
	`{"method":"initialized"}`,
	fmt.Sprintf(`{"id":%d,"method":"account/rateLimits/read"}`, rateLimitsID),
}

// ProbeUsage pregunta a Codex cuánto le queda a la cuenta.
func (t *Tool) ProbeUsage(ctx context.Context, acc domain.Account) (domain.Usage, error) {
	// Una tubería del sistema (no io.Pipe): app-server recibe el descriptor y,
	// si termina antes de tiempo, Run no se queda esperando a copiar la entrada.
	pr, pw, err := os.Pipe()
	if err != nil {
		return domain.Usage{}, fmt.Errorf("preparar la consulta a Codex: %w", err)
	}
	var closeIn sync.Once
	closeW := func() { closeIn.Do(func() { _ = pw.Close() }) }
	defer closeW()
	defer pr.Close()
	// Caben de sobra en la tubería: escribirlos no bloquea.
	if _, err := io.WriteString(pw, strings.Join(probeMessages, "\n")+"\n"); err != nil {
		return domain.Usage{}, fmt.Errorf("preparar la consulta a Codex: %w", err)
	}
	watch := &rpcWatch{done: closeW}
	c := sys.Cmd{Bin: t.bin(), Args: []string{"app-server"}, Stdin: pr, Stdout: watch, Timeout: probeTimeout}
	if acc.Home != "" {
		c.Env = []string{EnvVar + "=" + acc.Home}
	}
	out, err := t.Runner.Run(ctx, c)
	if resp, ok := watch.response(); ok {
		return parseRateLimits(resp, time.Now())
	}
	switch {
	case errors.Is(err, sys.ErrNotInstalled):
		return domain.Usage{}, ErrNoCodex
	case errors.Is(err, sys.ErrTimeout):
		return domain.Usage{}, errors.New("Codex no respondió a tiempo al preguntar lo que queda")
	case err != nil:
		return domain.Usage{}, fmt.Errorf("preguntar a Codex: %w", err)
	}
	msg := statusText(string(out.Stderr))
	if msg == "" {
		msg = fmt.Sprintf("terminó con el código %d", out.ExitCode)
	}
	return domain.Usage{}, fmt.Errorf("Codex no dijo lo que queda (¿versión sin app-server?): %s", msg)
}

// rpcWatch recibe la salida de app-server y se queda con la respuesta a
// account/rateLimits/read; al verla llama a done (cierra la entrada y
// app-server termina).
type rpcWatch struct {
	mu   sync.Mutex
	buf  []byte
	resp []byte
	got  bool
	done func()
}

func (w *rpcWatch) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.got {
		return len(p), nil
	}
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		line := w.buf[:i]
		w.buf = w.buf[i+1:]
		if isResponse(line, rateLimitsID) {
			w.resp, w.got = append([]byte(nil), line...), true
			w.buf = nil
			w.done()
			return len(p), nil
		}
	}
	if len(w.buf) > maxProbeLine {
		w.buf = nil
	}
	return len(p), nil
}

func (w *rpcWatch) response() ([]byte, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.resp, w.got
}

func isResponse(line []byte, id int) bool {
	var m struct {
		ID *int `json:"id"`
	}
	return json.Unmarshal(line, &m) == nil && m.ID != nil && *m.ID == id
}

type rpcWindow struct {
	UsedPercent        *float64 `json:"usedPercent"`
	WindowDurationMins *int     `json:"windowDurationMins"`
	ResetsAt           *int64   `json:"resetsAt"`
}

type rpcSnapshot struct {
	Primary   *rpcWindow `json:"primary"`
	Secondary *rpcWindow `json:"secondary"`
	PlanType  *string    `json:"planType"`
}

// parseRateLimits lee la respuesta de account/rateLimits/read.
func parseRateLimits(line []byte, now time.Time) (domain.Usage, error) {
	var r struct {
		Result *struct {
			RateLimits *rpcSnapshot `json:"rateLimits"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(line, &r) != nil {
		return domain.Usage{}, errors.New("Codex respondió algo que no se entiende")
	}
	if r.Error != nil {
		return domain.Usage{}, rpcError(r.Error.Message)
	}
	if r.Result == nil || r.Result.RateLimits == nil {
		return domain.Usage{}, errors.New("Codex no dio ningún límite para esta cuenta")
	}
	return snapshotUsage(r.Result.RateLimits, now)
}

// snapshotUsage traduce los límites de app-server (primary y secondary).
func snapshotUsage(rl *rpcSnapshot, now time.Time) (domain.Usage, error) {
	u := domain.Usage{ReadAt: now}
	if rl.PlanType != nil && *rl.PlanType != "unknown" {
		u.Plan = *rl.PlanType
	}
	for _, w := range []*rpcWindow{rl.Primary, rl.Secondary} {
		if w != nil && w.UsedPercent != nil {
			u.Windows = append(u.Windows, w.window())
		}
	}
	if len(u.Windows) == 0 {
		return domain.Usage{}, errors.New("Codex no dio ningún límite para esta cuenta")
	}
	return u, nil
}

func (w *rpcWindow) window() domain.UsageWindow {
	rw := rateWindow{UsedPercent: w.UsedPercent}
	if w.WindowDurationMins != nil {
		rw.WindowMinutes = *w.WindowDurationMins
	}
	if w.ResetsAt != nil {
		rw.ResetsAt = *w.ResetsAt
	}
	return rw.window()
}

func rpcError(msg string) error {
	if strings.Contains(strings.ToLower(msg), "authentication required") {
		return errors.New("la cuenta no tiene sesión de ChatGPT en Codex (con una clave de API no hay límites que consultar)")
	}
	msg = text.Trunc(text.Sanitize(msg), maxStatusText)
	if msg == "" {
		msg = "sin detalles"
	}
	return fmt.Errorf("Codex no pudo leer los límites: %s", msg)
}
