// Package update asks GitHub whether a newer docko release exists. It only
// reads the public releases API; nothing is downloaded or installed.
package update

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const latestURL = "https://api.github.com/repos/datumbrain/docko/releases/latest"

// Release is a published version worth telling the user about.
type Release struct {
	Version string `json:"version"` // tag, e.g. v1.0.1.261215
	URL     string `json:"url"`     // release page
}

// Check returns the latest release when it is newer than current, else nil.
// Any failure (offline, rate limit, odd version) is treated as "no update".
func Check(ctx context.Context, current string) *Release {
	return check(ctx, latestURL, current)
}

func check(ctx context.Context, url, current string) *Release {
	if _, ok := parse(current); !ok {
		return nil // dev or unparsable build
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "docko")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var body struct {
		Tag        string `json:"tag_name"`
		HTML       string `json:"html_url"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if json.NewDecoder(resp.Body).Decode(&body) != nil || body.Draft || body.Prerelease {
		return nil
	}
	if !Newer(body.Tag, current) || !strings.HasPrefix(body.HTML, "https://github.com/") {
		return nil
	}
	return &Release{Version: body.Tag, URL: body.HTML}
}

// Newer reports whether tag is a later version than current. Versions look
// like v1.2.3.261209; a describe suffix such as -4-gabc123-dirty is ignored.
func Newer(tag, current string) bool {
	a, ok1 := parse(tag)
	b, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func parse(v string) ([]int, bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexByte(v, '-'); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil, false
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}
