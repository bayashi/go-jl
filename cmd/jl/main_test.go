package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkip(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "jl.exe")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build jl: %v\n%s", err, out)
	}

	// The arrays are 5, 6 and 7 bytes. The short invalid line should not trigger -e.
	cmd := exec.CommandContext(t.Context(), bin, "--skip", "6", "-P", "-e")
	cmd.Stdin = strings.NewReader("[ 1 ]\n[ 12 ]\n[ 123 ]\n{]\n")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil || stderr.Len() != 0 {
		t.Errorf("jl: %v, stderr: %q", err, stderr.String())
	}
	if want := "[ 1 ]\n[12]\n[123]\n{]\n"; string(out) != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}
