//go:build !windows

package manager

import "os/exec"

func hide(c *exec.Cmd) {}
