package httpserver

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"strings"

	"github.com/felixge/httpsnoop"
)

// DefaultETagMaxBodyBytes is the default response size limit for automatic
// ETag generation. Larger responses are streamed without a generated ETag.
const DefaultETagMaxBodyBytes = 1 << 20

type etagResponseWriter struct {
	w            http.ResponseWriter
	maxBodyBytes int
	status       int // First final status, including the implicit 200 from Write.
	header       http.Header
	passthrough  bool
	body         bytes.Buffer
}

func withETag(next http.Handler, maxBodyBytes int) http.Handler {
	if maxBodyBytes <= 0 {
		maxBodyBytes = DefaultETagMaxBodyBytes
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ew := &etagResponseWriter{w: w, maxBodyBytes: maxBodyBytes}
		wrapped := httpsnoop.Wrap(w, httpsnoop.Hooks{
			WriteHeader: func(next httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
				return ew.writeHeader(next)
			},
			Write: func(_ httpsnoop.WriteFunc) httpsnoop.WriteFunc {
				return ew.writeBody
			},
			Flush: func(next httpsnoop.FlushFunc) httpsnoop.FlushFunc {
				return func() {
					_ = ew.startPassthrough(true)
					next()
				}
			},
			FlushError: func(next httpsnoop.FlushErrorFunc) httpsnoop.FlushErrorFunc {
				return func() error {
					return errors.Join(ew.startPassthrough(true), next())
				}
			},
			Hijack: func(next httpsnoop.HijackFunc) httpsnoop.HijackFunc {
				return func() (net.Conn, *bufio.ReadWriter, error) {
					if err := ew.startPassthrough(false); err != nil {
						return nil, nil, err
					}
					return next()
				}
			},
			ReadFrom: func(_ httpsnoop.ReadFromFunc) httpsnoop.ReadFromFunc {
				return func(src io.Reader) (int64, error) {
					return io.Copy(etagWriterFunc(ew.writeBody), src)
				}
			},
			EnableFullDuplex: func(next httpsnoop.EnableFullDuplexFunc) httpsnoop.EnableFullDuplexFunc {
				return func() error {
					if err := ew.startPassthrough(false); err != nil {
						return err
					}
					return next()
				}
			},
		})

		next.ServeHTTP(wrapped, r)
		if err := ew.finish(r); err != nil {
			slog.Error("ETag response", "err", err)
		}
	})
}

func (ew *etagResponseWriter) writeHeader(next httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
	return func(code int) {
		if ew.passthrough {
			next(code)
			return
		}
		if ew.status != 0 {
			return
		}
		if code >= 100 && code < 200 {
			// Only 101 ends the HTTP exchange and switches protocols.
			ew.passthrough = code == http.StatusSwitchingProtocols
			if ew.passthrough {
				ew.status = code
			}
			next(code)
			return
		}
		ew.status = code
		ew.header = ew.w.Header().Clone()
	}
}

func (ew *etagResponseWriter) writeBody(body []byte) (int, error) {
	switch ew.status {
	case http.StatusSwitchingProtocols, http.StatusNoContent, http.StatusNotModified:
		if len(body) == 0 {
			return 0, nil
		}
		return 0, http.ErrBodyNotAllowed
	}
	if ew.passthrough {
		return ew.w.Write(body)
	}
	if ew.status == 0 {
		ew.status = http.StatusOK
		ew.header = ew.w.Header().Clone()
	}
	if ew.body.Len()+len(body) <= ew.maxBodyBytes {
		return ew.body.Write(body)
	}
	if err := ew.startPassthrough(false); err != nil {
		return 0, err
	}
	return ew.w.Write(body)
}

// Send the headers as they were at the first final WriteHeader or Write.
// Trailers are the exception: their values are set after that point.
func (ew *etagResponseWriter) commit(code int) {
	h := ew.w.Header()
	trailers := make(http.Header)
	for _, line := range ew.header.Values("Trailer") {
		for key := range strings.SplitSeq(line, ",") {
			key = http.CanonicalHeaderKey(strings.TrimSpace(key))
			trailers[key] = h[key]
		}
	}
	for key, values := range h {
		if strings.HasPrefix(key, http.TrailerPrefix) {
			trailers[key] = values
		}
	}
	clear(h)
	maps.Copy(h, ew.header)
	ew.w.WriteHeader(code)
	maps.Copy(h, trailers)
}

func (ew *etagResponseWriter) startPassthrough(commitEmpty bool) error {
	if ew.passthrough {
		return nil
	}
	ew.passthrough = true

	if ew.status != 0 {
		ew.commit(ew.status)
	} else if commitEmpty {
		ew.w.WriteHeader(http.StatusOK)
	}
	if ew.body.Len() == 0 {
		return nil
	}
	_, err := ew.w.Write(ew.body.Bytes())
	ew.body.Reset()
	return err
}

func (ew *etagResponseWriter) finish(r *http.Request) error {
	if ew.passthrough {
		return nil
	}
	if ew.status == 0 {
		// Match net/http: a handler which writes nothing produces an implicit 200.
		return nil
	}

	body := ew.body.Bytes()
	if ew.status == http.StatusOK && len(body) != 0 && ew.header.Get("ETag") == "" {
		if _, explicit := ew.header["Content-Type"]; !explicit && ew.header.Get("Content-Encoding") == "" {
			ew.header.Set("Content-Type", http.DetectContentType(body))
		}
		sum := sha256.Sum256(body)
		tag := fmt.Sprintf(`"%x"`, sum)
		ew.header.Set("ETag", tag)
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && etagMatches(r.Header.Get("If-None-Match"), tag) {
			ew.header.Del("Content-Length")
			ew.commit(http.StatusNotModified)
			return nil
		}
	}

	ew.commit(ew.status)
	if len(body) == 0 {
		return nil
	}
	_, err := ew.w.Write(body)
	return err
}

func etagMatches(header, tag string) bool {
	for value := range strings.SplitSeq(header, ",") {
		value = strings.TrimSpace(value)
		if value == "*" || strings.TrimPrefix(value, "W/") == tag {
			return true
		}
	}
	return false
}

type etagWriterFunc func([]byte) (int, error)

func (fn etagWriterFunc) Write(body []byte) (int, error) {
	return fn(body)
}
