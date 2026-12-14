package httpserver

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestETagFirstStatusWins(t *testing.T) {
	for _, tc := range []struct {
		name  string
		first int
		body  string
		late  int
		want  int
		tag   bool
	}{
		{"implicit 200", 0, "hello", http.StatusInternalServerError, http.StatusOK, true},
		{"empty write", 0, "", http.StatusNotFound, http.StatusOK, false},
		{"late informational", 0, "hello", http.StatusEarlyHints, http.StatusOK, true},
		{"explicit 200", http.StatusOK, "hello", http.StatusBadRequest, http.StatusOK, true},
		{"explicit error", http.StatusBadRequest, "bad request", http.StatusOK, http.StatusBadRequest, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := withETag(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tc.first != 0 {
					w.WriteHeader(tc.first)
				}
				_, _ = w.Write([]byte(tc.body))
				w.WriteHeader(tc.late)
			}), 0)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			if rec.Code != tc.want || rec.Body.String() != tc.body {
				t.Fatalf("got %d %q, want %d %q", rec.Code, rec.Body.String(), tc.want, tc.body)
			}
			if tag := rec.Result().Header.Get("ETag"); (tag != "") != tc.tag {
				t.Fatalf("ETag = %q, want present = %t", tag, tc.tag)
			}
		})
	}
}

func TestETagInformationalHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	ew := &etagResponseWriter{w: rec}
	var forwarded []int
	writeHeader := ew.writeHeader(func(code int) { forwarded = append(forwarded, code) })
	writeHeader(http.StatusEarlyHints)
	writeHeader(http.StatusCreated)
	writeHeader(http.StatusEarlyHints)
	if err := ew.finish(httptest.NewRequest(http.MethodGet, "/", nil)); err != nil {
		t.Fatal(err)
	}
	if len(forwarded) != 1 || forwarded[0] != http.StatusEarlyHints || rec.Code != http.StatusCreated {
		t.Fatalf("informational headers = %v, final status = %d", forwarded, rec.Code)
	}
}

func TestETagConditionalGet(t *testing.T) {
	srv := New(Config{UseETag: true})
	srv.ServeMux().HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("response"))
		w.WriteHeader(http.StatusInternalServerError)
	})
	handler := srv.ServeMuxWithHandlers()

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/", nil))
	tag := first.Header().Get("ETag")
	if !strings.HasPrefix(tag, `"`) || !strings.HasSuffix(tag, `"`) {
		t.Fatalf("ETag is not a quoted entity-tag: %q", tag)
	}

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("If-None-Match", tag)
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, request)
	if second.Code != http.StatusNotModified {
		t.Fatalf("status: got %d, want %d", second.Code, http.StatusNotModified)
	}
	if second.Body.Len() != 0 {
		t.Fatalf("304 response has a body: %q", second.Body.String())
	}
}

func TestETagFlushSwitchesToStreaming(t *testing.T) {
	srv := New(Config{UseETag: true})
	srv.ServeMux().HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("first"))
		w.WriteHeader(http.StatusInternalServerError)
		w.(http.Flusher).Flush()
		_, _ = w.Write([]byte("second"))
	})

	recorder := httptest.NewRecorder()
	srv.ServeMuxWithHandlers().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if !recorder.Flushed {
		t.Fatal("response was not flushed")
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status after flush = %d", recorder.Code)
	}
	if tag := recorder.Header().Get("ETag"); tag != "" {
		t.Fatalf("streaming response unexpectedly has ETag %q", tag)
	}
	if body := recorder.Body.String(); body != "firstsecond" {
		t.Fatalf("body: got %q, want %q", body, "firstsecond")
	}
}

func TestETagConfiguredLimitSwitchesToStreaming(t *testing.T) {
	const limit = 16
	body := bytes.Repeat([]byte("x"), limit+1)
	srv := New(Config{UseETag: true, ETagMaxBodyBytes: limit})
	srv.ServeMux().HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body[:limit])
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write(body[limit:])
	})

	recorder := httptest.NewRecorder()
	srv.ServeMuxWithHandlers().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status after exceeding limit = %d", recorder.Code)
	}
	if tag := recorder.Header().Get("ETag"); tag != "" {
		t.Fatalf("large response unexpectedly has ETag %q", tag)
	}
	if !bytes.Equal(recorder.Body.Bytes(), body) {
		t.Fatal("large response body changed")
	}
}

func TestETagCommittedHeaders(t *testing.T) {
	for _, mode := range []string{"write", "header", "flush", "overflow", "empty"} {
		t.Run(mode, func(t *testing.T) {
			rec := httptest.NewRecorder()
			withETag(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				h := w.Header()
				h.Set("X-Value", "original")
				h.Set("Trailer", "X-Final")
				switch mode {
				case "header":
					w.WriteHeader(http.StatusOK)
				case "empty":
					_, _ = w.Write(nil)
				default:
					_, _ = w.Write([]byte("a"))
				}
				h["X-Value"][0] = "late"
				w.Header().Set("X-Late", "ignore")
				w.Header().Set("X-Final", "done")
				w.Header().Set(http.TrailerPrefix+"X-Extra", "value")
				switch mode {
				case "flush":
					w.(http.Flusher).Flush()
				case "overflow":
					_, _ = w.Write([]byte("bc"))
				case "header":
					_, _ = w.Write([]byte("x"))
				}
			}), 2).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
			resp := rec.Result()
			if resp.Header.Get("X-Value") != "original" || resp.Header.Get("X-Late") != "" || resp.Header.Get("X-Final") != "" {
				t.Errorf("response headers: %v", resp.Header)
			}
			if resp.Trailer.Get("X-Final") != "done" || resp.Trailer.Get("X-Extra") != "value" {
				t.Errorf("trailers: %v", resp.Trailer)
			}
		})
	}
}

func TestETagRejectsBody(t *testing.T) {
	for _, status := range []int{http.StatusSwitchingProtocols, http.StatusNoContent, http.StatusNotModified} {
		rec := httptest.NewRecorder()
		withETag(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			n, err := w.Write([]byte("forbidden"))
			if n != 0 || err != http.ErrBodyNotAllowed {
				t.Errorf("status %d: Write = %d, %v", status, n, err)
			}
		}), 0).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		if rec.Code != status || rec.Body.Len() != 0 {
			t.Errorf("got %d %q, want %d with no body", rec.Code, rec.Body.String(), status)
		}
	}
}
