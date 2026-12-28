//go:build linux

package tab

import (
	"context"
	"fmt"
	"os/exec"
)

func openTerminal(ctx context.Context, path string) (*exec.Cmd, error) {
	candidates := []struct {
		bin  string
		args []string
	}{
		{"konsole", []string{"--separate", "-e", "less", "-R", path}},
		{"ptyxis", []string{"--standalone", "--new-window", "--", "less", "-R", path}},
		{"gnome-terminal", []string{"--wait", "--", "less", "-R", path}},
		{"kitty", []string{"less", "-R", path}},
		{"alacritty", []string{"-e", "less", "-R", path}},
		{"xterm", []string{"-e", "less", "-R", path}},
	}

	for _, c := range candidates {
		if _, err := exec.LookPath(c.bin); err == nil {
			cmd := exec.CommandContext(ctx, c.bin, c.args...)
			if err := cmd.Start(); err != nil {
				return nil, fmt.Errorf("failed to start %s: %w", c.bin, err)
			}
			return cmd, nil
		}
	}

	return nil, fmt.Errorf("no supported terminal emulator found")
}
