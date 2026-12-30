//go:build !darwin

package tex

import "os/exec"

// Windows and Linux retain the existing trusted-input execution model.
func isolate(cmd *exec.Cmd) error { return nil }
