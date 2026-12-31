//go:build !windows

package memlogbridge

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}
