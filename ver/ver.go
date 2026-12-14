package ver

// Struct from: https://cs.opensource.google/go/x/tools/+/master:blog/atom/atom.go
// See also: https://gist.github.com/humorless/732371c7cdd3cf2478973ff76219b894

import (
	"context"
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/LeKovr/go-kit/slogger"
	"golang.org/x/tools/blog/atom"
)

// DefaultTimeout bounds a check when the HTTP client has no timeout.
const DefaultTimeout = 10 * time.Second

// Check logs outdated versions and errors. It can be called in a goroutine.
func Check(repo, version string) {
	_, _ = IsCheckOk(repo, version)
}

// IsCheckOk reports whether version matches the latest release or the feed is empty.
func IsCheckOk(repo, version string) (bool, error) {
	return CheckContext(context.Background(), repo, version)
}

// CheckContext checks the release feed with http.DefaultClient.
func CheckContext(ctx context.Context, repo, version string) (bool, error) {
	return CheckWithClient(ctx, nil, repo, version)
}

// CheckWithClient uses the supplied HTTP client. A nil client selects
// http.DefaultClient. The caller's deadline always takes precedence if earlier.
func CheckWithClient(ctx context.Context, client *http.Client, repo, version string) (bool, error) {
	feed, err := fetchFeed(ctx, client, repo)
	if err != nil {
		slog.WarnContext(ctx, "Version check failed", slogger.ErrAttr(err))
		return false, err
	}
	if len(feed.Entry) == 0 || version == feed.Entry[0].Title {
		return true, nil
	}

	item := feed.Entry[0]
	var link string
	if len(item.Link) > 0 {
		link = " See " + item.Link[0].Href
	}
	slog.InfoContext(ctx, "App version is outdated", "appVersion", version,
		"sourceVersion", item.Title, "sourceUpdated", item.Updated, "sourceLink", link)
	return false, nil
}

func fetchFeed(ctx context.Context, client *http.Client, repo string) (*atom.Feed, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if client.Timeout <= 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}

	url := strings.TrimSuffix(strings.TrimRight(repo, "/"), ".git")
	if hostPath, ok := strings.CutPrefix(url, "git@"); ok {
		url = "https://" + strings.Replace(hostPath, ":", "/", 1)
	}
	slog.DebugContext(ctx, "Check", "url", url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/releases.atom", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch releases.atom: HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	var feed atom.Feed
	if err := xml.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, fmt.Errorf("decode releases.atom: %w", err)
	}
	return &feed, nil
}
