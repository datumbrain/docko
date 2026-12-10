package docker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// shellScript is the .command file behind OpenShell: it deletes itself, then
// becomes `docker exec` running bash when the image has it, sh otherwise.
func shellScript(bin, id string) string {
	return fmt.Sprintf(`#!/bin/sh
rm -f "$0"
clear
exec %s exec -it %s sh -c 'command -v bash >/dev/null 2>&1 && exec bash; exec sh'
`, shQuote(bin), shQuote(id))
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// OpenShell opens a terminal window inside a running container. It goes through
// a .command file rather than AppleScript, so macOS asks for no automation
// permission and whichever terminal owns .command files is the one that opens.
func (c *Client) OpenShell(ctx context.Context, id string) error {
	id, err := arg("container", id)
	if err != nil {
		return err
	}
	if c.bin == "" {
		return errors.New("docker CLI not found")
	}
	f, err := os.CreateTemp("", "docko-shell-*.command")
	if err != nil {
		return err
	}
	path := f.Name()
	_, err = f.WriteString(shellScript(c.bin, id))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(path, 0o700)
	}
	if err == nil {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		var out []byte
		if out, err = exec.CommandContext(ctx, "/usr/bin/open", path).CombinedOutput(); err != nil {
			err = fmt.Errorf("could not open a terminal: %s", strings.TrimSpace(string(out)))
		}
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}
