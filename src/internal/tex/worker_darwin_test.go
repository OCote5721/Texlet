package tex

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWorkerSandbox(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	root := t.TempDir()
	work := filepath.Join(root, "job (1) '中文' $word")
	probe := filepath.Join(root, "test worker")
	private := filepath.Join(root, "sibling")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(private, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(private, filepath.Join(work, "alias")); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(ctx, "/usr/bin/cc", "testdata/worker.c", "-o", probe).CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEXLET_PRIVATE_CANARY", "private")
	t.Setenv("TEXINPUTS", root)
	for _, mode := range []string{"0", "1"} {
		cmd := exec.CommandContext(ctx, probe, mode, private, port)
		cmd.Dir = work
		if mode == "1" {
			if err := isolate(cmd); err != nil {
				t.Fatal(err)
			}
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("restricted=%s: %v %s", mode, err, out)
		}
		if err := os.Remove(filepath.Join(work, "own")); err != nil {
			t.Fatal(err)
		}
	}
	// A broken profile must not cause the tool to run without isolation.
	cmd := exec.CommandContext(ctx, probe, "0", private, port)
	cmd.Dir = work
	if err := isolate(cmd); err != nil {
		t.Fatal(err)
	}
	for i, v := range cmd.Args {
		if v == workerProfile {
			cmd.Args[i] = "(invalid-rule)"
		}
	}
	if err := cmd.Run(); err == nil {
		t.Fatal("invalid profile succeeded")
	}
	if _, err := os.Stat(filepath.Join(work, "own")); !os.IsNotExist(err) {
		t.Fatal("worker ran despite profile error")
	}
}

func TestIsolatedTeXInputs(t *testing.T) {
	if os.Getenv("TEXLET_TEST_XELATEX") != "1" {
		t.Skip("requires XeLaTeX")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "texletprivate.tex"), []byte(`\typeout{PRIVATE-CANARY}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEXINPUTS", root+":")
	for _, body := range []string{`\input{texletprivate.tex}`, `\input{` + filepath.Join(root, "texletprivate.tex") + `}`} {
		page, log, err := (XeLaTeX{}).Typeset(t.Context(), Source{preamble, body, "Text", ""})
		if err == nil || len(page.PDF) > 0 || strings.Contains(log, "PRIVATE-CANARY") {
			t.Fatalf("unexpected input: %v %s", err, log)
		}
	}
}
