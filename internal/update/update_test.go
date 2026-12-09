package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		tag, cur string
		want     bool
	}{
		{"v1.0.1.261215", "v1.0.0.261209", true},
		{"v1.0.0.261215", "v1.0.0.261209", true},
		{"v1.0.0.261209", "v1.0.0.261209", false},
		{"v1.0.0.261209", "v1.0.0.261209-3-gabc123-dirty", false},
		{"v1.0.0.261209", "v1.0.1.261201", false},
		{"v1.10.0.261209", "v1.9.0.261209", true},
		{"v1.0.0.261209", "dev", false},
		{"junk", "v1.0.0.261209", false},
	}
	for _, c := range cases {
		if got := Newer(c.tag, c.cur); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.tag, c.cur, got, c.want)
		}
	}
}

func serve(body string, code int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		w.Write([]byte(body))
	}))
}

func TestCheck(t *testing.T) {
	good := `{"tag_name":"v1.0.1.261215","html_url":"https://github.com/datumbrain/docko/releases/tag/v1.0.1.261215"}`
	s := serve(good, 200)
	defer s.Close()
	r := check(context.Background(), s.URL, "v1.0.0.261209")
	if r == nil || r.Version != "v1.0.1.261215" || r.URL == "" {
		t.Fatalf("got %+v", r)
	}
	if check(context.Background(), s.URL, "v1.0.1.261215") != nil {
		t.Error("same version should not offer an update")
	}
	if check(context.Background(), s.URL, "dev") != nil {
		t.Error("dev build should not check")
	}
	bad := serve(good, 404)
	defer bad.Close()
	if check(context.Background(), bad.URL, "v1.0.0.261209") != nil {
		t.Error("http error should mean no update")
	}
	pre := serve(`{"tag_name":"v9.0.0.1","html_url":"https://github.com/x","prerelease":true}`, 200)
	defer pre.Close()
	if check(context.Background(), pre.URL, "v1.0.0.261209") != nil {
		t.Error("prerelease should be ignored")
	}
}
