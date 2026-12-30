package tex

import (
	"context"
	"os/exec"
	"time"
)

// All external TeX and conversion processes must pass through this point.
// Never retry an isolation failure with the original command.
func runWorker(ctx context.Context, cmd *exec.Cmd) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := isolate(cmd); err != nil {
		return err
	}
	cmd.WaitDelay = time.Second
	configureCancellation(cmd)
	return cmd.Run()
}
