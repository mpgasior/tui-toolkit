package gfx

import (
	"io"

	"github.com/mpgasior/tui-toolkit/ansi"
)

func WriteStyleDiff(w io.Writer, buf []byte, prev, next Style) (int, error) {
	buf = AppendStyleDiff(buf, prev, next)
	return w.Write(buf)
}

func WriteBufferDiff(w io.Writer, buf []byte, prev, next *Buffer) (int, error) {
	buf = AppendBufferDiff(buf, prev, next)
	return w.Write(buf)
}

func WriteReset(w io.Writer) (int, error) {
	var buf [64]byte
	return w.Write(ansi.AppendSGRReset(buf[:0]))
}
