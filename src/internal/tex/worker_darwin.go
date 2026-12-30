package tex

import (
	_ "embed"
	"fmt"
	"os/exec"
	"path/filepath"
)

//go:embed worker_darwin.sb
var workerProfile string

// The fixed launcher sets hard limits before sandbox-exec. No document text,
// paths or profile values are interpolated into shell or sandbox source.
const launcher = `ulimit -c 0 && ulimit -t 20 && ulimit -f 32768 && ulimit -n 256 && exec /usr/bin/sandbox-exec "$@"`

func isolate(cmd *exec.Cmd) error {
	if _, err := exec.LookPath("/usr/bin/sandbox-exec"); err != nil {
		return fmt.Errorf("此系统缺少 sandbox-exec，已停止隔离任务 · %w", err)
	}
	work, err := filepath.EvalSymlinks(cmd.Dir)
	if err != nil || !filepath.IsAbs(work) || work == "/" {
		return fmt.Errorf("无法确定隔离工作目录")
	}
	bin, err := filepath.EvalSymlinks(cmd.Path)
	if err != nil || !filepath.IsAbs(bin) {
		return fmt.Errorf("无法定位隔离工具，请检查本机安装路径 · %s", cmd.Path)
	}
	// Keep argv[0] pointing at xelatex, even though the policy names xetex.
	cmd.Args = append([]string{"/bin/sh", "-c", launcher, "texlet",
		"-D", "WORK=" + work, "-D", "BIN=" + bin, "-p", workerProfile}, cmd.Args...)
	cmd.Path = "/bin/sh"
	cmd.Dir = work
	cmd.Env = []string{"HOME=" + work, "TMPDIR=" + work, "TMP=" + work, "TEMP=" + work,
		"PATH=/usr/bin:/bin", "LANG=en_US.UTF-8", "openin_any=p", "openout_any=p",
		"TEXMFOUTPUT=" + work, "TEXMFHOME=" + work, "TEXMFVAR=" + work, "TEXMFCONFIG=" + work}
	return nil
}
