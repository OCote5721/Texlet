//go:build !darwin && !linux

package tex

import "os/exec"

// CommandContext stops the direct child. Windows Job Object support is pending.
func configureCancellation(*exec.Cmd) {}
