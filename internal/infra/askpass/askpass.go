// Package askpass contesta lo que ssh pregunta al conectar (la contraseña,
// la frase de una llave, la huella de un servidor nuevo) sin que el secreto
// pase nunca por argv ni por el entorno (docs/API_v0.5.0.md §1.3).
//
// ssh ejecuta el programa de SSH_ASKPASS, que es este mismo copysse (Main), y
// él pide la respuesta al Broker del proceso que lanzó ssh por un socket Unix
// en una carpeta privada (0700). El Broker exige el token de esa oferta y, en
// Linux y macOS, que el otro extremo sea del mismo usuario; clasifica la
// pregunta y contesta solo lo que se ofreció para ese destino.
package askpass

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// Variables que llevan al hijo dónde preguntar. Ninguna es un secreto que
// sirva fuera: el socket solo lo abre este usuario y muere con la oferta.
const (
	EnvSocket = "COPYSSE_ASKPASS"
	EnvToken  = "COPYSSE_ASKPASS_TOKEN"
)

const (
	dialTimeout = 5 * time.Second
	ioTimeout   = 10 * time.Second
	maxPrompt   = 1 << 10
	maxLine     = 16 << 10
)

type request struct {
	Token  string `json:"token"`
	Prompt string `json:"prompt"`
}

type reply struct {
	OK     bool   `json:"ok"`
	Answer string `json:"answer,omitempty"`
}

// Main es el lado que ejecuta ssh: si EnvSocket está fijada, pide la
// respuesta a la pregunta args[1] y la escribe en out. ok es false si este
// proceso no se llamó para esto. Sin respuesta sale con 1 y no escribe nada.
func Main(args []string, getenv func(string) string, out io.Writer) (code int, ok bool) {
	path := getenv(EnvSocket)
	if path == "" {
		return 0, false
	}
	prompt := ""
	if len(args) > 1 {
		prompt = args[1]
	}
	answer, err := ask(path, getenv(EnvToken), prompt)
	if err != nil {
		return 1, true
	}
	if _, err := fmt.Fprintln(out, answer); err != nil {
		return 1, true
	}
	return 0, true
}

func ask(path, token, prompt string) (string, error) {
	if len(prompt) > maxPrompt {
		prompt = prompt[:maxPrompt]
	}
	c, err := net.DialTimeout("unix", path, dialTimeout)
	if err != nil {
		return "", err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(ioTimeout))
	if err := json.NewEncoder(c).Encode(request{Token: token, Prompt: strings.ToValidUTF8(prompt, "?")}); err != nil {
		return "", err
	}
	var r reply
	if err := readLine(c, &r); err != nil {
		return "", err
	}
	if !r.OK {
		return "", fmt.Errorf("sin respuesta")
	}
	return r.Answer, nil
}

// readLine lee una línea JSON con un tope.
func readLine(r io.Reader, v any) error {
	line, err := bufio.NewReader(io.LimitReader(r, maxLine)).ReadBytes('\n')
	defer clear(line)
	if err != nil {
		return err
	}
	return json.Unmarshal(line, v)
}
