// Package docker drives the docker CLI. Every call shells out to the same
// `docker` binary a terminal would use, so whatever context Docker Desktop,
// OrbStack or colima set up is the one docko talks to.
package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Apps launched from Finder get a bare PATH, so look in the usual install
// places too. Their directories are also put on the child's PATH, because the
// CLI calls helpers (docker-credential-desktop, compose) by name.
var searchDirs = []string{
	"/usr/local/bin",
	"/opt/homebrew/bin",
	"~/.docker/bin",
	"~/.orbstack/bin",
	"~/.rd/bin",
	"/Applications/Docker.app/Contents/Resources/bin",
}

// Client runs docker commands.
type Client struct {
	bin string
	env []string
}

// New finds the docker binary. It never fails: a missing binary surfaces as an
// error from the first call, which the UI shows as "Docker not found".
func New() *Client {
	home, _ := os.UserHomeDir()
	dirs := make([]string, 0, len(searchDirs))
	for _, d := range searchDirs {
		dirs = append(dirs, strings.Replace(d, "~", home, 1))
	}
	bin := ""
	if p, err := exec.LookPath("docker"); err == nil {
		bin = p
	} else {
		for _, d := range dirs {
			p := filepath.Join(d, "docker")
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				bin = p
				break
			}
		}
	}
	path := os.Getenv("PATH")
	for _, d := range dirs {
		if !strings.Contains(":"+path+":", ":"+d+":") {
			path += ":" + d
		}
	}
	env := append(os.Environ(), "PATH="+strings.TrimPrefix(path, ":"))
	return &Client{bin: bin, env: env}
}

func (c *Client) run(ctx context.Context, timeout time.Duration, args ...string) ([]byte, error) {
	if c.bin == "" {
		return nil, errors.New("docker CLI not found")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.bin, args...)
	cmd.Env = c.env
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("docker %s timed out", args[0])
		}
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return out.Bytes(), nil
}

// jsonLines decodes `--format '{{json .}}'` output, one object per line.
func jsonLines[T any](b []byte) ([]T, error) {
	var out []T
	for _, line := range bytes.Split(b, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var v T
		if err := json.Unmarshal(line, &v); err != nil {
			return nil, fmt.Errorf("unexpected docker output: %w", err)
		}
		out = append(out, v)
	}
	return out, nil
}

// arg refuses values that the CLI would read as a flag.
func arg(kind, v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", fmt.Errorf("%s is empty", kind)
	}
	if strings.HasPrefix(v, "-") {
		return "", fmt.Errorf("invalid %s %q", kind, v)
	}
	return v, nil
}

// Status is the daemon's health.
type Status struct {
	OK      bool   `json:"ok"`
	Version string `json:"version"`
	Context string `json:"context"`
	Error   string `json:"error"`
}

// Status asks the daemon for its version; a stopped daemon is not an error,
// just OK=false with the CLI's message.
func (c *Client) Status(ctx context.Context) Status {
	out, err := c.run(ctx, 5*time.Second, "version", "--format", "{{.Server.Version}}")
	ctxName := ""
	if b, err := c.run(ctx, 3*time.Second, "context", "show"); err == nil {
		ctxName = strings.TrimSpace(string(b))
	}
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "Cannot connect") || strings.Contains(msg, "daemon running") {
			msg = "Docker is not running"
		}
		return Status{Context: ctxName, Error: msg}
	}
	return Status{OK: true, Version: strings.TrimSpace(string(out)), Context: ctxName}
}

// Container is one row of `docker ps -a`.
type Container struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	State   string `json:"state"`  // running, exited, paused, created, restarting, dead
	Status  string `json:"status"` // "Up 3 hours", "Exited (0) 2 days ago"
	Ports   []Port `json:"ports"`
	Project string `json:"project"` // compose project, "" when standalone
	Service string `json:"service"`
	Created string `json:"created"`
}

// Port is a published port.
type Port struct {
	Host      int    `json:"host"`
	Container int    `json:"container"`
	Proto     string `json:"proto"`
}

type psRow struct {
	ID, Names, Image, State, Status, Ports, Labels, RunningFor string
}

// Containers lists every container, running or not.
func (c *Client) Containers(ctx context.Context) ([]Container, error) {
	out, err := c.run(ctx, 10*time.Second, "ps", "-a", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	rows, err := jsonLines[psRow](out)
	if err != nil {
		return nil, err
	}
	list := make([]Container, 0, len(rows))
	for _, r := range rows {
		labels := parseLabels(r.Labels)
		list = append(list, Container{
			ID:      r.ID,
			Name:    strings.Split(r.Names, ",")[0],
			Image:   r.Image,
			State:   r.State,
			Status:  r.Status,
			Ports:   ParsePorts(r.Ports),
			Project: labels["com.docker.compose.project"],
			Service: labels["com.docker.compose.service"],
			Created: r.RunningFor,
		})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

func parseLabels(s string) map[string]string {
	m := map[string]string{}
	for _, kv := range strings.Split(s, ",") {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[k] = v
		}
	}
	return m
}

// ParsePorts reads the Ports column ("0.0.0.0:8080->80/tcp, :::8080->80/tcp,
// 5432/tcp") and keeps published ports once each, IPv4 and IPv6 bindings of
// the same port collapsed.
func ParsePorts(s string) []Port {
	seen := map[string]bool{}
	var out []Port
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		hostPart, ctrPart, ok := strings.Cut(part, "->")
		if !ok {
			continue // exposed but not published
		}
		i := strings.LastIndex(hostPart, ":")
		host, err := strconv.Atoi(hostPart[i+1:])
		if err != nil {
			continue // ranges like 8000-8010 are left out
		}
		ctr, proto, _ := strings.Cut(ctrPart, "/")
		cport, err := strconv.Atoi(ctr)
		if err != nil {
			continue
		}
		key := fmt.Sprintf("%d/%d/%s", host, cport, proto)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, Port{Host: host, Container: cport, Proto: proto})
	}
	return out
}

// Stat is live usage for a running container.
type Stat struct {
	CPU string `json:"cpu"`
	Mem string `json:"mem"`
}

// Stats samples CPU and memory for running containers, keyed by full ID.
// It takes a second or two, so the UI polls it separately from the list.
func (c *Client) Stats(ctx context.Context) (map[string]Stat, error) {
	out, err := c.run(ctx, 15*time.Second, "stats", "--no-stream", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	type row struct{ ID, CPUPerc, MemUsage string }
	rows, err := jsonLines[row](out)
	if err != nil {
		return nil, err
	}
	m := make(map[string]Stat, len(rows))
	for _, r := range rows {
		mem, _, _ := strings.Cut(r.MemUsage, " / ")
		m[r.ID] = Stat{CPU: r.CPUPerc, Mem: strings.TrimSpace(mem)}
	}
	return m, nil
}

// Act runs start, stop, restart or rm on one or more containers.
func (c *Client) Act(ctx context.Context, verb string, ids []string) error {
	args := []string{}
	switch verb {
	case "start", "stop", "restart":
		args = append(args, verb)
	case "remove":
		args = append(args, "rm", "-f")
	default:
		return fmt.Errorf("unknown action %q", verb)
	}
	if len(ids) == 0 {
		return errors.New("no containers given")
	}
	for _, id := range ids {
		v, err := arg("container", id)
		if err != nil {
			return err
		}
		args = append(args, v)
	}
	_, err := c.run(ctx, 2*time.Minute, args...)
	return err
}

// Logs returns the last n lines of stdout and stderr, interleaved as docker
// prints them.
func (c *Client) Logs(ctx context.Context, id string, n int) (string, error) {
	id, err := arg("container", id)
	if err != nil {
		return "", err
	}
	if n <= 0 {
		n = 300
	}
	if c.bin == "" {
		return "", errors.New("docker CLI not found")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.bin, "logs", "--tail", strconv.Itoa(n), id)
	cmd.Env = c.env
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return "", err
	}
	return string(out), nil
}

// Image is one row of `docker images`.
type Image struct {
	ID      string `json:"id"`
	Repo    string `json:"repo"`
	Tag     string `json:"tag"`
	Size    string `json:"size"`
	Created string `json:"created"`
}

// Images lists local images.
func (c *Client) Images(ctx context.Context) ([]Image, error) {
	out, err := c.run(ctx, 10*time.Second, "images", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	type row struct{ ID, Repository, Tag, Size, CreatedSince string }
	rows, err := jsonLines[row](out)
	if err != nil {
		return nil, err
	}
	list := make([]Image, 0, len(rows))
	for _, r := range rows {
		list = append(list, Image{ID: r.ID, Repo: r.Repository, Tag: r.Tag, Size: r.Size, Created: r.CreatedSince})
	}
	return list, nil
}

// RemoveImage deletes an image by ID or reference.
func (c *Client) RemoveImage(ctx context.Context, ref string) error {
	ref, err := arg("image", ref)
	if err != nil {
		return err
	}
	_, err = c.run(ctx, time.Minute, "rmi", ref)
	return err
}

// Volume is one row of `docker volume ls`.
type Volume struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
}

// Volumes lists volumes.
func (c *Client) Volumes(ctx context.Context) ([]Volume, error) {
	out, err := c.run(ctx, 10*time.Second, "volume", "ls", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	type row struct{ Name, Driver string }
	rows, err := jsonLines[row](out)
	if err != nil {
		return nil, err
	}
	list := make([]Volume, 0, len(rows))
	for _, r := range rows {
		list = append(list, Volume{Name: r.Name, Driver: r.Driver})
	}
	return list, nil
}

// RemoveVolume deletes a volume. Docker refuses if a container uses it.
func (c *Client) RemoveVolume(ctx context.Context, name string) error {
	name, err := arg("volume", name)
	if err != nil {
		return err
	}
	_, err = c.run(ctx, time.Minute, "volume", "rm", name)
	return err
}

// RunSpec is the small form behind the Run button.
type RunSpec struct {
	Image   string   `json:"image"`
	Name    string   `json:"name"`
	Ports   []string `json:"ports"`   // "8080:80"
	Env     []string `json:"env"`     // "KEY=value"
	Volumes []string `json:"volumes"` // "name:/path" or "/host/path:/path", optionally ":ro"
	Command string   `json:"command"`
}

// RunArgs builds the `docker run -d` argument list for a spec.
func RunArgs(s RunSpec) ([]string, error) {
	image, err := arg("image", s.Image)
	if err != nil {
		return nil, err
	}
	args := []string{"run", "-d"}
	if n := strings.TrimSpace(s.Name); n != "" {
		if _, err := arg("name", n); err != nil {
			return nil, err
		}
		args = append(args, "--name", n)
	}
	for _, p := range s.Ports {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if _, err := arg("port", p); err != nil {
			return nil, err
		}
		args = append(args, "-p", p)
	}
	for _, e := range s.Env {
		if e = strings.TrimSpace(e); e == "" {
			continue
		}
		if !strings.Contains(e, "=") || strings.HasPrefix(e, "=") {
			return nil, fmt.Errorf("env %q must look like KEY=value", e)
		}
		args = append(args, "-e", e)
	}
	for _, v := range s.Volumes {
		if v = strings.TrimSpace(v); v == "" {
			continue
		}
		if err := checkVolume(v); err != nil {
			return nil, err
		}
		args = append(args, "-v", v)
	}
	cmd, err := SplitCommand(s.Command)
	if err != nil {
		return nil, err
	}
	args = append(args, image)
	args = append(args, cmd...)
	return args, nil
}

var volumeName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]+$`)

// checkVolume accepts "name:/path" and "/host/path:/path", each with an
// optional ":ro" or ":rw".
func checkVolume(v string) error {
	parts := strings.Split(v, ":")
	if len(parts) == 1 || len(parts) > 3 {
		return fmt.Errorf("volume %q must look like name:/path or /host/path:/path", v)
	}
	src, dst := parts[0], parts[1]
	if !strings.HasPrefix(src, "/") && !volumeName.MatchString(src) {
		if strings.ContainsAny(src, "/~") {
			return fmt.Errorf("volume %q needs a full host path, starting with /", v)
		}
		return fmt.Errorf("volume %q needs a volume name or a full host path before the colon", v)
	}
	if !strings.HasPrefix(dst, "/") || filepath.Clean(dst) == "/" {
		return fmt.Errorf("volume %q needs a full container path after the colon, like /data", v)
	}
	if len(parts) == 3 && parts[2] != "ro" && parts[2] != "rw" {
		return fmt.Errorf("volume %q can only end in :ro or :rw", v)
	}
	return nil
}

// SplitCommand splits a command line the way a shell would for plain words:
// spaces separate arguments, single and double quotes group them, and a
// backslash escapes the next character outside single quotes. Nothing is
// expanded; the words go straight to docker as arguments.
func SplitCommand(s string) ([]string, error) {
	var out []string
	var cur strings.Builder
	inWord := false
	var quote rune
	escaped := false
	for _, r := range s {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped, inWord = true, true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == ' ' || r == '\t' || r == '\n':
			if inWord {
				out = append(out, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if quote != 0 || escaped {
		return nil, errors.New("command has an unclosed quote or a trailing backslash")
	}
	if inWord {
		out = append(out, cur.String())
	}
	return out, nil
}

// Run starts a detached container, pulling the image first if needed, and
// returns its ID.
func (c *Client) Run(ctx context.Context, s RunSpec) (string, error) {
	args, err := RunArgs(s)
	if err != nil {
		return "", err
	}
	out, err := c.run(ctx, 15*time.Minute, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
