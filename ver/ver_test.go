package ver_test

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/LeKovr/go-kit/ver"
	"github.com/alecthomas/assert"
)

const (
	emptyFeed = `<feed xmlns="http://www.w3.org/2005/Atom"/>`
	releases  = `<feed xmlns="http://www.w3.org/2005/Atom">
		<entry><title>v2</title><updated>2025-01-01T00:00:00Z</updated>
			<link href="https://example.org/org/app/releases/tag/v2"/>
		</entry>
		<entry><title>v1</title></entry>
	</feed>`
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func response(code int, body string) *http.Response {
	return &http.Response{
		StatusCode: code,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func useDefaultTransport(t *testing.T, fn roundTripFunc) {
	t.Helper()
	old := http.DefaultTransport
	http.DefaultTransport = fn
	t.Cleanup(func() { http.DefaultTransport = old })
}

func ExampleCheck() {
	go ver.Check("git@example.org:org/app.git", "v1")
}

func TestIsCheckOk(t *testing.T) {
	for _, tc := range []struct {
		name, repo, version, feed string
		want                      bool
	}{
		{"current", "https://example.org/org/app.git", "v2", releases, true},
		{"older release", "git@example.org:org/app.git", "v1", releases, false},
		{"empty feed", "https://example.org/org/app/", "v1", emptyFeed, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useDefaultTransport(t, func(r *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "https://example.org/org/app/releases.atom", r.URL.String())
				if _, ok := r.Context().Deadline(); !ok {
					t.Error("version check has no deadline")
				}
				return response(http.StatusOK, tc.feed), nil
			})
			ok, err := ver.IsCheckOk(tc.repo, tc.version)
			assert.NoError(t, err)
			assert.Equal(t, tc.want, ok)
		})
	}
}

func TestCheckLogsOutdatedVersion(t *testing.T) {
	useDefaultTransport(t, func(*http.Request) (*http.Response, error) {
		return response(http.StatusOK, releases), nil
	})
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	ver.Check("https://example.org/org/app", "v1")
	for _, field := range []string{
		"App version is outdated", `"appVersion":"v1"`, `"sourceVersion":"v2"`,
		"2025-01-01T00:00:00Z", "https://example.org/org/app/releases/tag/v2",
	} {
		assert.Contains(t, buf.String(), field)
	}
}

func TestCheckInvalidURL(t *testing.T) {
	ok, err := ver.CheckContext(t.Context(), "https://[invalid", "v1")
	if ok || err == nil {
		t.Fatalf("invalid URL returned (%t, %v)", ok, err)
	}
}

func TestCheckHTTPError(t *testing.T) {
	useDefaultTransport(t, func(*http.Request) (*http.Response, error) {
		return response(http.StatusServiceUnavailable, emptyFeed), nil
	})
	ok, err := ver.IsCheckOk("https://example.org/org/app", "v1")
	if ok || err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("503 with a valid empty feed returned (%t, %v)", ok, err)
	}
}

func TestCheckTransportError(t *testing.T) {
	failure := errors.New("offline")
	useDefaultTransport(t, func(*http.Request) (*http.Response, error) {
		return nil, failure
	})
	ok, err := ver.IsCheckOk("https://example.org/org/app", "v1")
	if ok || !errors.Is(err, failure) {
		t.Fatalf("transport failure returned (%t, %v)", ok, err)
	}
}

func TestCheckContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	useDefaultTransport(t, func(r *http.Request) (*http.Response, error) {
		if r.Context().Err() == nil {
			t.Fatal("request lost caller cancellation")
		}
		return nil, r.Context().Err()
	})
	ok, err := ver.CheckContext(ctx, "https://example.org/org/app", "v1")
	if ok || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled request returned (%t, %v)", ok, err)
	}
}

func TestCheckTimeout(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		caller, client, want time.Duration
	}{
		{"default", 0, 0, ver.DefaultTimeout},
		{"caller", time.Second, 0, time.Second},
		{"client", 0, 2 * time.Second, 2 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx := t.Context()
				if tc.caller > 0 {
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, tc.caller)
					defer cancel()
				}
				client := &http.Client{
					Timeout: tc.client,
					Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
						<-r.Context().Done()
						return nil, r.Context().Err()
					}),
				}
				start := time.Now()
				ok, err := ver.CheckWithClient(ctx, client, "https://example.org/org/app", "v1")
				if ok || !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("timeout returned (%t, %v)", ok, err)
				}
				assert.Equal(t, tc.want, time.Since(start))
			})
		})
	}
}

func TestCheckInvalidFeed(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, "http://example.org:8080/org/app/releases.atom", r.URL.String())
		return response(http.StatusOK, `<feed xmlns="http://www.w3.org/2005/Atom">`), nil
	})}
	ok, err := ver.CheckWithClient(t.Context(), client, "http://example.org:8080/org/app.git", "v1")
	var syntaxErr *xml.SyntaxError
	if ok || !errors.As(err, &syntaxErr) {
		t.Fatalf("invalid feed returned (%t, %v)", ok, err)
	}
}
