package main

import (
	"bytes"
	"io"
)

// panicTraceWriter streams a child program's stderr unchanged until a
// Go panic/fatal-error header starts. From that point the crash output
// is held until the child exits, when finish renders it through the
// source-map-aware stack rewriter. Normal stderr keeps streaming —
// buffering everything would change interactive behavior just because
// the program might crash later.
type panicTraceWriter struct {
	dst       io.Writer
	render    func(string) string
	pending   []byte
	capturing bool
	captured  bytes.Buffer
}

func newPanicTraceWriter(dst io.Writer, render func(string) string) *panicTraceWriter {
	return &panicTraceWriter{dst: dst, render: render}
}

func (w *panicTraceWriter) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		if w.capturing {
			_, _ = w.captured.Write(p)
			return total, nil
		}
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			w.pending = append(w.pending, p...)
			return total, nil
		}
		line := make([]byte, 0, len(w.pending)+i+1)
		line = append(line, w.pending...)
		line = append(line, p[:i+1]...)
		w.pending = w.pending[:0]
		if bytes.HasPrefix(line, []byte("panic:")) || bytes.HasPrefix(line, []byte("fatal error:")) {
			w.capturing = true
			_, _ = w.captured.Write(line)
		} else if _, err := w.dst.Write(line); err != nil {
			return total - len(p), err
		}
		p = p[i+1:]
	}
	return total, nil
}

// finish flushes the writer after the child exits. A captured crash is
// rendered as one unit; anything else is byte-identical program stderr.
func (w *panicTraceWriter) finish() {
	if w.capturing {
		out := w.captured.String()
		if w.render != nil {
			out = w.render(out)
		}
		_, _ = io.WriteString(w.dst, out)
		return
	}
	if len(w.pending) > 0 {
		_, _ = w.dst.Write(w.pending)
		w.pending = nil
	}
}
