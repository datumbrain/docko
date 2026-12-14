package docker

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Disk is how much space docker's data takes.
type Disk struct {
	Total  string `json:"total"`  // "2.3GB"
	Detail string `json:"detail"` // one line per kind
}

// DiskUsage adds up `docker system df`. It can take a few seconds on a full
// disk, so the UI loads it on its own.
func (c *Client) DiskUsage(ctx context.Context) (Disk, error) {
	out, err := c.run(ctx, time.Minute, "system", "df", "--format", "{{json .}}")
	if err != nil {
		return Disk{}, err
	}
	return parseDisk(out)
}

// docker prints decimal units, largest first here so the first fit wins.
var sizeUnits = []struct {
	name  string
	bytes float64
}{{"TB", 1e12}, {"GB", 1e9}, {"MB", 1e6}, {"kB", 1e3}, {"B", 1}}

func parseDisk(b []byte) (Disk, error) {
	type row struct{ Type, Size string }
	rows, err := jsonLines[row](b)
	if err != nil {
		return Disk{}, err
	}
	var total float64
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		total += parseSize(r.Size)
		lines = append(lines, fmt.Sprintf("%s: %s", r.Type, r.Size))
	}
	return Disk{Total: formatSize(total), Detail: strings.Join(lines, "\n")}, nil
}

func parseSize(s string) float64 {
	for _, u := range sizeUnits {
		if n, ok := strings.CutSuffix(s, u.name); ok {
			v, _ := strconv.ParseFloat(n, 64)
			return v * u.bytes
		}
	}
	return 0
}

func formatSize(v float64) string {
	for _, u := range sizeUnits {
		if v >= u.bytes {
			return strconv.FormatFloat(v/u.bytes, 'f', 1, 64) + u.name
		}
	}
	return "0B"
}
