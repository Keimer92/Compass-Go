package container

import (
	"bytes"
	"testing"
)

// BenchmarkFeedTui simula la salida de una TUI: muchos trozos pequenos con
// secuencias de escape y repintados de pantalla.
func BenchmarkFeedTui(b *testing.B) {
	chunk := bytes.Repeat([]byte("\x1b[H\x1b[2Jlinea de estado   \x1b[10;1H\x1b[38;5;141mtexto\x1b[0m\r\n"), 8)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sb := newScrollback(120, 30)
		for j := 0; j < 200; j++ {
			sb.Feed(chunk)
		}
	}
}
