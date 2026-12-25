package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func Test_Run_keeps_summary_on_stdout_and_emits_diagnostic_on_success(t *testing.T) {
	abidiff, abigen := os.Getenv("ABI_REPLAY_ABIDIFF"), os.Getenv("ABI_REPLAY_ABIGEN")
	if abidiff == "" && abigen == "" {
		t.Skip("set ABI_REPLAY_ABIDIFF and ABI_REPLAY_ABIGEN to absolute paths to the pinned replay tools")
	}
	if !filepath.IsAbs(abidiff) || !filepath.IsAbs(abigen) {
		t.Fatal("ABI_REPLAY_ABIDIFF and ABI_REPLAY_ABIGEN must both be absolute paths")
	}
	temp := t.TempDir()
	binary := filepath.Join(temp, "abi-evolution-oracle.exe")
	if output, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
	// Generated binding builds may update go.sum. Use a disposable module.
	root := filepath.Join("..", "..")
	if err := os.CopyFS(filepath.Join(temp, "corpus"), os.DirFS(filepath.Join(root, "corpus"))); err != nil {
		t.Fatalf("copy corpus: %v", err)
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(temp, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	var stderr bytes.Buffer
	command := exec.CommandContext(t.Context(), binary, "run", filepath.Join(temp, "replay"), abidiff, abigen)
	command.Dir = temp
	command.Stderr = &stderr
	stdout, err := command.Output()
	if err != nil {
		t.Fatalf("replay did not exit 0: %v\n%s", err, stderr.String())
	}
	const want = "probes: D=12 N=12 E=12 C=8 S=6 baseline=50 score=73 verdict=NO-GO\n"
	if string(stdout) != want {
		t.Errorf("replay stdout = %q, want %q", stdout, want)
	}
	if strings.TrimSpace(stderr.String()) == "" {
		t.Fatal("successful replay emitted no diagnostic on stderr")
	}
	t.Logf("stdout: %s stderr: %s", stdout, &stderr)
}
