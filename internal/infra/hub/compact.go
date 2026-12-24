package hub

import "strings"

// compact deja un script sin las líneas que son solo un comentario ni la
// sangría. Los scripts viajan en la orden de ssh, que en Windows no puede pasar
// de 32767 letras. Ninguno tiene cadenas ni documentos de varias líneas en los
// que la sangría cuente.
func compact(src string) string {
	var b strings.Builder
	for l := range strings.Lines(src) {
		if l = strings.TrimLeft(l, " \t"); l != "\n" && !strings.HasPrefix(l, "#") {
			b.WriteString(l)
		}
	}
	return b.String()
}

// gateHub es hub.sh para la puerta de un grupo: sin las órdenes de los
// workspaces, que allí no valen.
func gateHub(src string) string {
	head, rest, _ := strings.Cut(src, "#[propio")
	_, tail, _ := strings.Cut(rest, "\n#propio]\n")
	return compact(head + "\n" + tail)
}
