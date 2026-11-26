package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// DefaultTeamMaxStore es el tope del almacén de un grupo si el
// administrador no elige otro (server setup --team --max-store): 10 GiB.
// Un objeto es una conversación cifrada (pocos MiB, rara vez más de 50) y
// se guardan como mucho KeepChatRevs versiones de cada una, así que caben
// cientos de conversaciones; y es una parte pequeña del disco de un VPS
// normal (25-160 GB), que el almacén comparte con el resto del servidor.
const DefaultTeamMaxStore int64 = 10 << 30

// MinTeamMaxStore es el tope más pequeño que vale (0 = sin tope): un índice
// puede ocupar hasta 64 MiB.
const MinTeamMaxStore int64 = 64 << 20

// sizeUnits son los sufijos de ParseStoreSize (múltiplos de 1024).
var sizeUnits = map[string]int64{"": 1, "K": 1 << 10, "M": 1 << 20, "G": 1 << 30, "T": 1 << 40}

// ParseStoreSize lee el tope de un almacén: un número de bytes, o con K, M,
// G o T (también KB, MiB…, sin distinguir mayúsculas, en múltiplos de
// 1024). "0" es sin tope; si no, como mucho 1 PiB y al menos
// MinTeamMaxStore.
func ParseStoreSize(s string) (int64, error) {
	t := strings.ToUpper(strings.TrimSpace(s))
	t = strings.TrimSuffix(strings.TrimSuffix(t, "B"), "I")
	i := strings.IndexFunc(t, func(r rune) bool { return r < '0' || r > '9' })
	if i < 0 {
		i = len(t)
	}
	unit, ok := sizeUnits[t[i:]]
	n, err := strconv.ParseInt(t[:i], 10, 64)
	if !ok || err != nil || n < 0 || n > (1<<50)/unit {
		return 0, fmt.Errorf("tamaño no válido %q: usa un número con M o G (por ejemplo 10G), o 0 para no poner tope", s)
	}
	if n*unit > 0 && n*unit < MinTeamMaxStore {
		return 0, fmt.Errorf("el tope del almacén tiene que ser de al menos %d MiB (o 0, sin tope)", MinTeamMaxStore>>20)
	}
	return n * unit, nil
}
