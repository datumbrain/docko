package docker

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParsePorts(t *testing.T) {
	got := ParsePorts("0.0.0.0:8080->80/tcp, :::8080->80/tcp, 5432/tcp, 127.0.0.1:9000->9000/udp, 0.0.0.0:7000-7001->7000-7001/tcp")
	want := []Port{{8080, 80, "tcp"}, {9000, 9000, "udp"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if ParsePorts("") != nil {
		t.Fatal("empty column should give no ports")
	}
}

func TestParseLabels(t *testing.T) {
	m := parseLabels("com.docker.compose.project=shop,com.docker.compose.service=db,empty=")
	if m["com.docker.compose.project"] != "shop" || m["com.docker.compose.service"] != "db" {
		t.Fatalf("got %v", m)
	}
}

func TestJSONLines(t *testing.T) {
	rows, err := jsonLines[psRow]([]byte(`{"ID":"a","Names":"web","State":"running"}` + "\n\n" + `{"ID":"b","Names":"db","State":"exited"}` + "\n"))
	if err != nil || len(rows) != 2 || rows[1].Names != "db" {
		t.Fatalf("got %v %v", rows, err)
	}
	if _, err := jsonLines[psRow]([]byte("not json")); err == nil {
		t.Fatal("want error on garbage")
	}
}

func TestRunArgs(t *testing.T) {
	got, err := RunArgs(RunSpec{
		Image:   "nginx:alpine",
		Name:    "web",
		Ports:   []string{"8080:80", " "},
		Env:     []string{"A=1", ""},
		Volumes: []string{"data:/var/lib/data", " /Users/me/my site:/srv:ro ", ""},
		Command: "nginx -g 'daemon off;'",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"run", "-d", "--name", "web", "-p", "8080:80", "-e", "A=1", "-v", "data:/var/lib/data", "-v", "/Users/me/my site:/srv:ro", "nginx:alpine", "nginx", "-g", "daemon off;"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestRunArgsRejectsFlags(t *testing.T) {
	bad := []RunSpec{
		{Image: ""},
		{Image: "--privileged"},
		{Image: "nginx", Name: "-v"},
		{Image: "nginx", Ports: []string{"--network=host"}},
		{Image: "nginx", Env: []string{"novalue"}},
		{Image: "nginx", Env: []string{"=x"}},
	}
	for _, s := range bad {
		if _, err := RunArgs(s); err == nil {
			t.Errorf("want error for %+v", s)
		}
	}
}

func TestCheckVolume(t *testing.T) {
	for _, v := range []string{"data:/data", "my_vol.1-a:/data:rw", "/host:/data", "/host path:/data:ro"} {
		if err := checkVolume(v); err != nil {
			t.Errorf("%q: %v", v, err)
		}
	}
	bad := map[string]string{
		"data":            "must look like",
		"/data":           "must look like",
		"a:/b:ro:x":       "must look like",
		"--privileged:/x": "volume name",
		"-v:/x":           "volume name",
		":/data":          "volume name",
		"./src:/data":     "full host path",
		"~/src:/data":     "full host path",
		"data:rel":        "container path",
		"data:":           "container path",
		"data:/":          "container path",
		"data:/data:":     ":ro",
		"data:/data:rx":   ":ro",
	}
	for v, want := range bad {
		_, err := RunArgs(RunSpec{Image: "nginx", Volumes: []string{v}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error mentioning %q", v, err, want)
		}
	}
}

func TestActValidates(t *testing.T) {
	c := &Client{bin: "/nonexistent"}
	if err := c.Act(t.Context(), "explode", []string{"x"}); err == nil {
		t.Error("unknown verb accepted")
	}
	if err := c.Act(t.Context(), "stop", nil); err == nil {
		t.Error("empty id list accepted")
	}
	if err := c.Act(t.Context(), "stop", []string{"--all"}); err == nil {
		t.Error("flag-like id accepted")
	}
}

func TestEventRelevant(t *testing.T) {
	cases := map[Event]bool{
		{Type: "container", Action: "start"}:                        true,
		{Type: "container", Action: "health_status: healthy"}:       true,
		{Type: "container", Action: "exec_start: /bin/sh -c check"}: false,
		{Type: "container", Action: "top"}:                          false,
		{Type: "image", Action: "pull"}:                             true,
		{Type: "volume", Action: "destroy"}:                         true,
		{Type: "network", Action: "connect"}:                        false,
	}
	for e, want := range cases {
		if e.Relevant() != want {
			t.Errorf("%s %q: got %v", e.Type, e.Action, !want)
		}
	}
}

func TestSplitCommand(t *testing.T) {
	cases := map[string][]string{
		"":                         nil,
		"  sleep   10 ":            {"sleep", "10"},
		`sh -c "echo hi; sleep 1"`: {"sh", "-c", "echo hi; sleep 1"},
		`echo 'a "b" c' d\ e`:      {"echo", `a "b" c`, "d e"},
		`printf ""`:                {"printf", ""},
		`echo "it's"`:              {"echo", "it's"},
	}
	for in, want := range cases {
		got, err := SplitCommand(in)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{`echo "open`, `echo 'open`, `echo \`} {
		if _, err := SplitCommand(bad); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}

func TestShellScriptRuns(t *testing.T) {
	// Stand in for docker with echo, under a path that needs quoting.
	dir := filepath.Join(t.TempDir(), "it's docker")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "docker")
	if err := os.Symlink("/bin/echo", bin); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "x.command")
	if err := os.WriteFile(script, []byte(shellScript(bin, "abc")), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(script).Output()
	if err != nil || !strings.Contains(string(out), "exec -it abc sh -c command -v bash") {
		t.Fatalf("got %q, %v", out, err)
	}
	if _, err := os.Stat(script); !os.IsNotExist(err) {
		t.Error("script should delete itself")
	}
}

func TestOpenShellRejectsFlags(t *testing.T) {
	if err := (&Client{bin: "/nonexistent"}).OpenShell(t.Context(), "--privileged"); err == nil {
		t.Error("flag-like id accepted")
	}
}

func TestParseBuildCache(t *testing.T) {
	images := `{"Type":"Images","Reclaimable":"9GB (90%)"}` + "\n"
	cases := map[string]string{
		images: "",
		images + `{"Type":"Build Cache","Reclaimable":"0B"}`:          "",
		images + `{"Type":"Build Cache","Reclaimable":"1.2GB"}`:       "1.2GB",
		images + `{"Type":"Build Cache","Reclaimable":"1.2GB (40%)"}`: "1.2GB",
	}
	for in, want := range cases {
		if got, err := parseBuildCache([]byte(in)); err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
}
