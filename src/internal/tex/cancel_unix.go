//go:build darwin || linux

package tex

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// Stop the TeX driver and its helpers together on cancellation.
func configureCancellation(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}
