package docker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
)

// Event is one line of `docker events`.
type Event struct {
	Type   string `json:"Type"`   // container, image, volume, network
	Action string `json:"Action"` // start, die, destroy, pull, health_status: healthy, ...
	Actor  struct {
		ID string `json:"ID"`
	} `json:"Actor"`
}

// Relevant drops events that do not change anything docko shows. Health
// checks fire exec_create/exec_start/exec_die every few seconds per container.
func (e Event) Relevant() bool {
	switch e.Type {
	case "container", "image", "volume":
	default:
		return false
	}
	return !strings.HasPrefix(e.Action, "exec_") && e.Action != "top" && e.Action != "attach" && e.Action != "resize"
}

// Watch streams engine events until ctx is cancelled or the engine goes away
// (the CLI exits when the daemon stops). It blocks; each relevant event is
// passed to fn. The returned error is nil only when ctx was cancelled.
func (c *Client) Watch(ctx context.Context, fn func(Event)) error {
	if c.bin == "" {
		return errors.New("docker CLI not found")
	}
	cmd := exec.CommandContext(ctx, c.bin, "events", "--format", "{{json .}}",
		"--filter", "type=container", "--filter", "type=image", "--filter", "type=volume")
	cmd.Env = c.env
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var e Event
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Relevant() {
			fn(e)
		}
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return nil
	}
	if err == nil {
		err = errors.New("docker events stream ended")
	}
	return err
}
