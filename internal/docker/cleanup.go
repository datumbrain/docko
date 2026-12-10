package docker

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"time"
)

// Reclaimable is what CleanUp would remove.
type Reclaimable struct {
	BuildCache string `json:"buildCache"` // "1.2GB", "" when there is none
	Images     int    `json:"images"`     // dangling (untagged) images
}

// Reclaimable asks docker what can be cleaned up. `system df` can take a few
// seconds on a full disk, so the UI loads it separately from the image list.
// Its own "Images" figure is ignored: that one counts tagged images too.
func (c *Client) Reclaimable(ctx context.Context) (Reclaimable, error) {
	var r Reclaimable
	ids, err := c.run(ctx, 10*time.Second, "images", "-q", "--no-trunc", "--filter", "dangling=true")
	if err != nil {
		return r, err
	}
	r.Images = len(bytes.Fields(ids))
	out, err := c.run(ctx, time.Minute, "system", "df", "--format", "{{json .}}")
	if err != nil {
		return r, err
	}
	r.BuildCache, err = parseBuildCache(out)
	return r, err
}

func parseBuildCache(b []byte) (string, error) {
	type row struct{ Type, Reclaimable string }
	rows, err := jsonLines[row](b)
	if err != nil {
		return "", err
	}
	for _, x := range rows {
		if x.Type != "Build Cache" {
			continue
		}
		size, _, _ := strings.Cut(x.Reclaimable, " (") // "1.2GB (40%)"
		if size = strings.TrimSpace(size); size != "0B" {
			return size, nil
		}
	}
	return "", nil
}

// CleanUp removes dangling images and unused build cache. Containers, tagged
// images and volumes are never touched. The cache is tried even if the images
// fail.
func (c *Client) CleanUp(ctx context.Context) error {
	_, err := c.run(ctx, 10*time.Minute, "image", "prune", "-f")
	_, err2 := c.run(ctx, 10*time.Minute, "builder", "prune", "-f")
	return errors.Join(err, err2)
}
