package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Volume is one row of `docker volume ls`, with what uses it.
type Volume struct {
	Name   string      `json:"name"`
	Driver string      `json:"driver"`
	UsedBy []VolumeUse `json:"usedBy"` // containers mounting it, stopped ones included
}

// VolumeUse is a container that mounts a volume.
type VolumeUse struct {
	Name    string `json:"name"`
	Running bool   `json:"running"`
}

// Volumes lists volumes and the containers that use them. It fails rather
// than call a volume unused when the containers could not be read.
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
	out, err = c.run(ctx, 10*time.Second, "ps", "-a", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	uses, err := parseVolumeUses(out)
	if err != nil {
		return nil, err
	}
	list := make([]Volume, 0, len(rows))
	for _, r := range rows {
		u := uses[r.Name]
		if u == nil {
			u = []VolumeUse{}
		}
		list = append(list, Volume{Name: r.Name, Driver: r.Driver, UsedBy: u})
	}
	return list, nil
}

// parseVolumeUses reads the Mounts column of `docker ps --no-trunc`, which
// holds volume names and host paths alike, separated by commas.
func parseVolumeUses(b []byte) (map[string][]VolumeUse, error) {
	type row struct{ Names, State, Mounts string }
	rows, err := jsonLines[row](b)
	if err != nil {
		return nil, err
	}
	uses := map[string][]VolumeUse{}
	for _, r := range rows {
		use := VolumeUse{Name: strings.Split(r.Names, ",")[0], Running: r.State == "running"}
		seen := map[string]bool{} // one volume can be mounted twice
		for _, m := range strings.Split(r.Mounts, ",") {
			if m = strings.TrimSpace(m); m != "" && !seen[m] {
				seen[m] = true
				uses[m] = append(uses[m], use)
			}
		}
	}
	return uses, nil
}

// VolumeSizes returns what each volume takes on disk ("76.49MB"), by name,
// leaving out those docker does not know. Docker measures everything it holds
// to answer, so this can take a while; the UI loads it after the list.
func (c *Client) VolumeSizes(ctx context.Context) (map[string]string, error) {
	out, err := c.run(ctx, 2*time.Minute, "system", "df", "-v", "--format", "{{json .Volumes}}")
	if err != nil {
		return nil, err
	}
	return parseVolumeSizes(out)
}

func parseVolumeSizes(b []byte) (map[string]string, error) {
	var rows []struct{ Name, Size string }
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, fmt.Errorf("unexpected docker output: %w", err)
	}
	m := map[string]string{}
	for _, r := range rows {
		if r.Size != "" && r.Size != "N/A" {
			m[r.Name] = r.Size
		}
	}
	return m, nil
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
