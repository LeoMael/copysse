package bundle

import "bytes"

// filterLines aplica f a cada línea de data (sin su salto, "\n" o "\r\n",
// que se conserva igual que la presencia o ausencia del salto final). Si f
// devuelve nil, la línea se quita con su salto. Es el filtro de
// app.ExportEntry: el de un grupo (app.ShareScrubber).
func filterLines(data []byte, f func([]byte) []byte) []byte {
	if f == nil {
		return data
	}
	out := make([]byte, 0, len(data))
	for len(data) > 0 {
		line := data
		end := []byte(nil)
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			line, data = data[:i], data[i+1:]
			end = []byte("\n")
		} else {
			data = nil
		}
		if bytes.HasSuffix(line, []byte("\r")) && end != nil {
			line, end = line[:len(line)-1], []byte("\r\n")
		}
		if got := f(line); got != nil {
			out = append(append(out, got...), end...)
		}
	}
	return out
}
