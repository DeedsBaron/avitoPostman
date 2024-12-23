package zstd

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/DataDog/zstd"
)

func ServerMW(opts ...Option) func(h http.Handler) http.Handler {
	o := newOptions(opts...)
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get(headerUpgrade) != "" {
				h.ServeHTTP(w, r)
				return
			}

			if r.Header.Get(headerContentEncoding) == encodingZstd {
				reader := zstd.NewReader(r.Body)
				defer reader.Close()

				r.Body = reader
				r.ContentLength = -1
				r.Header.Del(headerContentLength)
			}

			if strings.Contains(r.Header.Get(headerAcceptEncoding), encodingZstd) {
				rw := newResponseWriter(w, &o)
				defer rw.Close()

				w = rw
				r.Header.Del(headerAcceptEncoding)
			}

			h.ServeHTTP(w, r)
		})
	}
}

func newResponseWriter(w http.ResponseWriter, o *options) *responseWriter {
	buf := bytesBufferPool.Get().(*bytes.Buffer)
	buf.Reset()

	return &responseWriter{
		ResponseWriter: w,
		statusCode:     0,
		options:        o,
		buf:            buf,
		writer:         nil,
		written:        0,
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	options    *options

	buf     *bytes.Buffer
	writer  *zstd.Writer
	written int
}

func (w *responseWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if w.writer != nil {
		return w.writer.Write(b)
	}

	if int64(w.written+len(b)) >= w.options.minLength {
		w.Header().Set(headerVary, headerAcceptEncoding)
		w.Header().Set(headerContentEncoding, encodingZstd)
		w.Header().Del(headerContentLength)

		w.writeHeaderBeforeBody()

		w.writer = zstd.NewWriterLevel(w.ResponseWriter, w.options.level)
		_, err := w.writer.Write(w.buf.Bytes())
		if err != nil {
			return 0, err
		}

		return w.writer.Write(b)
	}

	n, _ := w.buf.Write(b)
	w.written += n

	return n, nil
}

func (w *responseWriter) Close() {
	if w.writer != nil { // write is initialized, so we need to close it
		_ = w.writer.Close()
	} else if w.statusCode > 0 || w.buf.Len() > 0 { // we have something to write
		w.writeHeaderBeforeBody()
		_, _ = w.ResponseWriter.Write(w.buf.Bytes())
	}

	bytesBufferPool.Put(w.buf)
}

func (w *responseWriter) writeHeaderBeforeBody() {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	w.ResponseWriter.WriteHeader(w.statusCode)
}
